// Package planner builds a producer→consumer execution plan from the runtime
// preconditions declared across a set of scenario files. It validates that every
// declared precondition has exactly one producer (FR-019), that every
// {VARIABLE} reference actually consumed by a scenario resolves to a producer
// (FR-018, FR-019), detects circular dependencies (FR-020), and emits
// topologically ordered execution levels in which independent scenarios may
// run concurrently (FR-018/FR-018a). Scenarios annotated as a variable's
// cleanup owner are additionally ordered after every other consumer of that
// variable, so destructive cleanup never races an in-progress consumer.
package planner

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/ilyaus/api-test-runner/internal/model"
	"github.com/ilyaus/api-test-runner/internal/report"
)

// Node identifies one scenario within its owning file.
type Node struct {
	File     *model.ScenarioFile
	Scenario *model.Scenario
}

// Plan is the topologically ordered execution plan. Scenarios within a level are
// independent; levels run in order so a consumer always follows its producers.
type Plan struct {
	Levels [][]Node
}

var producerScenarioRe = regexp.MustCompile(`(?i)scenario\s+(\d+)`)

// Build assembles the execution plan. On any resolvability or acyclicity
// violation it returns the corresponding GlobalErrors and a zero plan; callers
// must abort the run when len(errs) > 0 (FR-019, FR-020).
func Build(files []*model.ScenarioFile) (Plan, []report.GlobalError) {
	nodes := collectNodes(files)
	index := indexNodes(nodes)

	edges, errs := resolveEdges(files, nodes, index)
	if len(errs) > 0 {
		return Plan{}, errs
	}

	levels, cyclic := topoLevels(nodes, edges)
	if len(cyclic) > 0 {
		return Plan{}, []report.GlobalError{{
			Kind:   report.KindCycle,
			Detail: fmt.Sprintf("circular precondition dependency among scenarios: %s", strings.Join(cyclic, ", ")),
		}}
	}
	return Plan{Levels: levels}, nil
}

func collectNodes(files []*model.ScenarioFile) []Node {
	var nodes []Node
	for _, f := range files {
		for i := range f.Scenarios {
			nodes = append(nodes, Node{File: f, Scenario: &f.Scenarios[i]})
		}
	}
	return nodes
}

// indexNodes maps each scenario to its position in the node slice.
func indexNodes(nodes []Node) map[*model.Scenario]int {
	idx := make(map[*model.Scenario]int, len(nodes))
	for i, n := range nodes {
		idx[n.Scenario] = i
	}
	return idx
}

// resolveEdges matches each declared precondition to its single producer
// scenario, records the produced value on that producer, and returns the
// producer→consumer dependency edges as adjacency lists keyed by node index.
//
// Dependency edges come from three sources, in order:
//
//  1. Explicit Required By scenario numbers declared alongside each
//     precondition (resolved within the declaring file).
//  2. Every scenario's inferred Consumes list — the {VARIABLE} tokens actually
//     referenced in its endpoint, payload, or expected body — regardless of
//     whether the Required By column happens to name that scenario. This
//     closes a race where a Required By cell omits a scenario that still
//     depends on the value (FR-018).
//  3. Cleanup-owner scenarios (Required By cells annotated "(cleanup owner)"):
//     every other consumer of the same variable, across any file, is ordered
//     before the cleanup owner so destructive cleanup cannot race a
//     still-running consumer.
func resolveEdges(files []*model.ScenarioFile, nodes []Node, index map[*model.Scenario]int) (map[int][]int, []report.GlobalError) {
	var errs []report.GlobalError

	producerByVar := map[string]int{}
	unsatisfiable := map[string]bool{}
	consumersByVar := map[string]map[int]bool{}
	cleanupOwnersByVar := map[string]map[int]bool{}

	addConsumer := func(variable string, idx int) {
		set, ok := consumersByVar[variable]
		if !ok {
			set = map[int]bool{}
			consumersByVar[variable] = set
		}
		set[idx] = true
	}
	addCleanupOwner := func(variable string, idx int) {
		set, ok := cleanupOwnersByVar[variable]
		if !ok {
			set = map[int]bool{}
			cleanupOwnersByVar[variable] = set
		}
		set[idx] = true
	}

	// Pass 1: resolve exactly one producer per declared precondition; record
	// explicit Required By consumers and validate cleanup-owner declarations.
	for _, f := range files {
		for pi := range f.Preconditions {
			pc := &f.Preconditions[pi]
			producers := matchProducers(pc, nodes)
			if len(producers) == 0 {
				errs = append(errs, report.GlobalError{
					Kind:   report.KindPrecondition,
					File:   f.Path,
					Detail: fmt.Sprintf("precondition %q cannot be satisfied: no provided scenario produces it (source %q, required by %v)", pc.Variable, pc.Source.Raw, pc.RequiredBy),
				})
				unsatisfiable[pc.Variable] = true
				continue
			}
			if len(producers) > 1 {
				errs = append(errs, report.GlobalError{
					Kind:   report.KindPrecondition,
					File:   f.Path,
					Detail: fmt.Sprintf("precondition %q is ambiguous: %d scenarios match producer %q", pc.Variable, len(producers), pc.Source.ProducerOp),
				})
				unsatisfiable[pc.Variable] = true
				continue
			}
			prod := producers[0]
			recordProduced(nodes[prod].Scenario, pc)
			producerByVar[pc.Variable] = prod

			for _, ref := range pc.RequiredBy {
				if cons, ok := resolveScenarioRef(ref, f, nodes, index); ok {
					addConsumer(pc.Variable, cons)
				}
			}

			for _, ref := range pc.CleanupOwners {
				owner, ok := resolveScenarioRef(ref, f, nodes, index)
				if !ok {
					errs = append(errs, report.GlobalError{
						Kind: report.KindPrecondition,
						File: f.Path,
						Detail: fmt.Sprintf(
							"precondition %q names cleanup owner %s, which does not exist",
							pc.Variable, scenarioRefLabel(ref),
						),
					})
					continue
				}
				if !scenarioConsumesVariable(nodes[owner].Scenario, pc.Variable) {
					errs = append(errs, report.GlobalError{
						Kind: report.KindPrecondition,
						File: f.Path,
						Detail: fmt.Sprintf(
							"precondition %q names %s as cleanup owner, but that scenario does not reference {%s}",
							pc.Variable, scenarioRefLabel(ref), pc.Variable,
						),
					})
					continue
				}
				addConsumer(pc.Variable, owner)
				addCleanupOwner(pc.Variable, owner)
			}
		}
	}

	// Pass 2: infer additional consumers directly from {VARIABLE} references,
	// independent of the Required By column. A variable already known to be
	// unsatisfiable (pass 1) is skipped here to avoid a duplicate diagnostic.
	for idx, n := range nodes {
		for _, variable := range n.Scenario.Consumes {
			if unsatisfiable[variable] {
				continue
			}
			if _, ok := producerByVar[variable]; !ok {
				errs = append(errs, report.GlobalError{
					Kind: report.KindPrecondition,
					File: n.File.Path,
					Detail: fmt.Sprintf(
						"scenario %d references {%s}, but no scenario declares it as a produced precondition value",
						n.Scenario.Number, variable,
					),
				})
				unsatisfiable[variable] = true
				continue
			}
			addConsumer(variable, idx)
		}
	}

	if len(errs) > 0 {
		sortErrors(errs)
		return nil, errs
	}

	es := newEdgeSet()

	// Pass 3: producer → consumer edges.
	for variable, prod := range producerByVar {
		for cons := range consumersByVar[variable] {
			es.add(prod, cons)
		}
	}

	// Pass 4: consumer → cleanup-owner edges.
	for variable, owners := range cleanupOwnersByVar {
		for cons := range consumersByVar[variable] {
			for owner := range owners {
				es.add(cons, owner)
			}
		}
	}

	return es.edges, nil
}

// edgeSet accumulates producer→consumer edges with self-loop and duplicate
// suppression.
type edgeSet struct {
	edges map[int][]int
	seen  map[[2]int]bool
}

func newEdgeSet() *edgeSet {
	return &edgeSet{edges: map[int][]int{}, seen: map[[2]int]bool{}}
}

func (es *edgeSet) add(from, to int) {
	if from == to {
		return
	}
	key := [2]int{from, to}
	if es.seen[key] {
		return
	}
	es.seen[key] = true
	es.edges[from] = append(es.edges[from], to)
}

// scenarioConsumesVariable reports whether s references variable via a
// {VARIABLE} token in its endpoint, payload, or expected body.
func scenarioConsumesVariable(s *model.Scenario, variable string) bool {
	for _, v := range s.Consumes {
		if v == variable {
			return true
		}
	}
	return false
}

// matchProducers returns the node indices whose scenario produces the
// precondition value, matched by HTTP method + path and (when present) the
// producer scenario number embedded in the source description.
func matchProducers(pc *model.Precondition, nodes []Node) []int {
	method, path := splitOp(pc.Source.ProducerOp)
	wantNum := producerScenarioNumber(pc.Source.Raw)

	var out []int
	for i, n := range nodes {
		s := n.Scenario
		if !strings.EqualFold(s.Method, method) {
			continue
		}
		if basePath(s.PathAndQuery) != path {
			continue
		}
		if wantNum > 0 && s.Number != wantNum {
			continue
		}
		out = append(out, i)
	}
	return out
}

func recordProduced(producer *model.Scenario, pc *model.Precondition) {
	for _, pv := range producer.Produces {
		if pv.Variable == pc.Variable {
			return
		}
	}
	producer.Produces = append(producer.Produces, model.ProducedValue{
		Variable:      pc.Variable,
		ResponseField: pc.Source.ResponseField,
		IsHeader:      pc.Source.IsHeader,
	})
}

func findScenario(f *model.ScenarioFile, number int, index map[*model.Scenario]int) (int, bool) {
	for i := range f.Scenarios {
		if f.Scenarios[i].Number == number {
			return index[&f.Scenarios[i]], true
		}
	}
	return 0, false
}

// resolveScenarioRef resolves a ScenarioRef to a node index. A bare reference
// (Op == "") resolves within f, the file declaring the precondition, exactly
// as scenario numbers always have. A qualified reference (e.g. from
// "`DELETE /notes/{id}` Scenario 1") resolves by matching method + path
// template across all provided files, then the scenario number within that
// operation, so a single Required By cell can name consumers/owners declared
// in other scenario files. Path templates are compared with their "{...}"
// segments normalized (see normalizePathTemplate), since the documented path
// (e.g. "/notes/{id}") typically uses a generic placeholder name while the
// scenario's actual endpoint uses the runtime variable name (e.g.
// "/notes/{CREATED_NOTE_ID_1}").
func resolveScenarioRef(ref model.ScenarioRef, f *model.ScenarioFile, nodes []Node, index map[*model.Scenario]int) (int, bool) {
	if ref.Op == "" {
		return findScenario(f, ref.Number, index)
	}
	method, path := splitOp(ref.Op)
	wantPath := normalizePathTemplate(path)
	for i, n := range nodes {
		if !strings.EqualFold(n.Scenario.Method, method) {
			continue
		}
		if normalizePathTemplate(n.Scenario.PathAndQuery) != wantPath {
			continue
		}
		if n.Scenario.Number == ref.Number {
			return i, true
		}
	}
	return 0, false
}

// scenarioRefLabel formats a ScenarioRef for diagnostics, including its
// operation qualifier when present.
func scenarioRefLabel(ref model.ScenarioRef) string {
	if ref.Op == "" {
		return fmt.Sprintf("Scenario %d", ref.Number)
	}
	return fmt.Sprintf("%s Scenario %d", ref.Op, ref.Number)
}

// topoLevels runs Kahn's algorithm layer by layer. It returns the ordered levels
// and, if a cycle prevents full ordering, the labels of the scenarios still
// involved in the cycle.
func topoLevels(nodes []Node, edges map[int][]int) (levels [][]Node, cyclic []string) {
	indeg := make([]int, len(nodes))
	for _, tos := range edges {
		for _, to := range tos {
			indeg[to]++
		}
	}

	remaining := len(nodes)
	done := make([]bool, len(nodes))
	for remaining > 0 {
		var level []int
		for i := 0; i < len(nodes); i++ {
			if !done[i] && indeg[i] == 0 {
				level = append(level, i)
			}
		}
		if len(level) == 0 {
			break // cycle: no zero-indegree node remains
		}
		var lvl []Node
		for _, i := range level {
			done[i] = true
			lvl = append(lvl, nodes[i])
		}
		for _, i := range level {
			for _, to := range edges[i] {
				indeg[to]--
			}
		}
		levels = append(levels, lvl)
		remaining -= len(level)
	}

	if remaining > 0 {
		for i := range nodes {
			if !done[i] {
				cyclic = append(cyclic, label(nodes[i]))
			}
		}
	}
	return levels, cyclic
}

func label(n Node) string {
	return fmt.Sprintf("%s#%d", n.File.Path, n.Scenario.Number)
}

func splitOp(op string) (method, path string) {
	fields := strings.Fields(strings.TrimSpace(op))
	if len(fields) >= 2 {
		return fields[0], basePath(fields[1])
	}
	if len(fields) == 1 {
		return "", fields[0]
	}
	return "", ""
}

// basePath strips any query string and trailing slash for stable matching.
func basePath(p string) string {
	if i := strings.IndexByte(p, '?'); i >= 0 {
		p = p[:i]
	}
	p = strings.TrimSpace(p)
	if len(p) > 1 {
		p = strings.TrimRight(p, "/")
	}
	return p
}

// normalizePathTemplate reduces every "{...}" path segment to a common
// placeholder so two path templates that differ only in variable naming
// (e.g. the documented "/notes/{id}" vs. a scenario's actual runtime
// template "/notes/{CREATED_NOTE_ID_1}") compare as equivalent.
func normalizePathTemplate(p string) string {
	segments := strings.Split(basePath(p), "/")
	for i, seg := range segments {
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			segments[i] = "{}"
		}
	}
	return strings.Join(segments, "/")
}

func producerScenarioNumber(raw string) int {
	if m := producerScenarioRe.FindStringSubmatch(raw); m != nil {
		var n int
		fmt.Sscanf(m[1], "%d", &n)
		return n
	}
	return 0
}

func sortErrors(errs []report.GlobalError) {
	sort.SliceStable(errs, func(i, j int) bool {
		if errs[i].File != errs[j].File {
			return errs[i].File < errs[j].File
		}
		return errs[i].Detail < errs[j].Detail
	})
}

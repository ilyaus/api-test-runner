// Package planner builds a producer→consumer execution plan from the runtime
// preconditions declared across a set of scenario files. It validates that every
// declared precondition has exactly one producer (FR-019), detects circular
// dependencies (FR-020), and emits topologically ordered execution levels in
// which independent scenarios may run concurrently (FR-018/FR-018a).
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
func resolveEdges(files []*model.ScenarioFile, nodes []Node, index map[*model.Scenario]int) (map[int][]int, []report.GlobalError) {
	edges := map[int][]int{}
	seenEdge := map[[2]int]bool{}
	var errs []report.GlobalError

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
				continue
			}
			if len(producers) > 1 {
				errs = append(errs, report.GlobalError{
					Kind:   report.KindPrecondition,
					File:   f.Path,
					Detail: fmt.Sprintf("precondition %q is ambiguous: %d scenarios match producer %q", pc.Variable, len(producers), pc.Source.ProducerOp),
				})
				continue
			}
			prod := producers[0]
			recordProduced(nodes[prod].Scenario, pc)

			for _, consumerNum := range pc.RequiredBy {
				cons, ok := findScenario(f, consumerNum, index)
				if !ok {
					continue
				}
				key := [2]int{prod, cons}
				if prod != cons && !seenEdge[key] {
					seenEdge[key] = true
					edges[prod] = append(edges[prod], cons)
				}
			}
		}
	}
	if len(errs) > 0 {
		sortErrors(errs)
		return nil, errs
	}
	return edges, nil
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

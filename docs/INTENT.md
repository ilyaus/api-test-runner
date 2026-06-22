# Project Intent

## Overview
Light weight Go application/service that will be responsible for execution of test scenarios against REST API endpoints.  This application should run as CLI and it will be be deployed into AWS Lambda.

## Scenario Definition
Test scenarios will be provided in Markdown format.  Markdown file may include multiple test scenarios.

Application shall receive a path to folder with markdown scenario files, or a single markdown file.

Test scenarios should support the “preconditions” concept.  Test scenarios can create resources that are referenced in other scenarios.  For example, `get` or `delete` resource scenarios may declare preconditions that resource ID must be available to be retrieved or deleted.  Such resources must be created by `create` resource scenarios.  All preconditions must be resolved with provided test scenarios.  If there is a precondition for ITEM_ID, but there is no create scenario to create ITEM_ID, test execution must fail with detailed error.

All markdown files MUST follow a predefined template with well defined structure.  If there is a failure in parsing the test scenario, test execution must fail with detailed error.

API Scenario Template: `docs/templates/api-scenario-template.md`

## Required Input
User must provide the following information:
- Path to test scenarios (folder or markdown file)
- Base URL of the REST API service to be tested
- Authentication config: list of supported user types along with authentication/entitlments data.  This could be:
    - Entitlment header values
    - OAuth2.0 token values
    - Way/method of how to get auth info
# Companies

## Purpose

Which companies and users there are.

- Tests: [companies_test.go](../../internal/companies/companies_test.go)
- Plans: [database](../plans/database.md)

## Requirements

### Requirement: Companies
A company MUST have a name.

#### Scenario: A company that I add is there when I look for it
- **WHEN** I add the company "Initech"
- **THEN** I find "Initech" when I look for it

#### Scenario: A company without a name is refused
- **WHEN** I add a company with only spaces as its name
- **THEN** it is refused
- **AND** no company was added

### Requirement: Users
A login MUST belong to exactly one user.

#### Scenario: The same login cannot become two users
- **GIVEN** Ada is a user
- **WHEN** a second user is added with Ada's login
- **THEN** it is refused
- **AND** Ada is unchanged

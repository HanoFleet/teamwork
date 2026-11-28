## ADDED Requirements

### Requirement: Bounded MySQL connection reuse

Each application's MySQL pool MUST permit up to 10 idle connections, with at most 10 open connections and a maximum connection lifetime of 30 minutes. Existing timeout, authorization, and transactional behavior MUST remain in force.

#### Scenario: Released connections are reusable

- **GIVEN** a reachable isolated MySQL database and a fresh application pool with no competing callers
- **WHEN** the verifier holds and releases all 10 connections, then reacquires 10 in the same pool within 30 minutes
- **THEN** the two sets of MySQL connection IDs are identical, the open count stays within 10, and the idle limit closes 0 connections

#### Scenario: Failed task dependency preserves its error contract

- **GIVEN** a synthetic student passes authentication and the database operation for the task query fails
- **WHEN** the task state is requested
- **THEN** the API returns 503, and the response contains the existing sanitized error

#### Scenario: Invalid submission input

- **GIVEN** an authenticated synthetic student with an assignment in their own class
- **WHEN** the student submits malformed JSON to the assignment submission endpoint
- **THEN** the API returns 400 and no submission or grading task is created

#### Scenario: Student material upload is denied

- **GIVEN** a synthetic student with an active session
- **WHEN** the student calls the teacher material upload endpoint
- **THEN** the API returns 403 without changing the material table, knowledge entries, or upload directory

#### Scenario: Task in another class is hidden

- **GIVEN** an existing class A task and a student authenticated in class B
- **WHEN** the student reads the class A task
- **THEN** the API returns 404 with the same response shape as a missing task, without a business write

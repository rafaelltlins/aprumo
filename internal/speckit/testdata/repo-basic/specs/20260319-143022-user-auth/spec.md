# Feature Specification: User Auth

**Feature Branch**: `20260319-143022-user-auth`

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST let users sign in with email and password.
- **FR-002**: System MUST lock an account after 5 failed attempts (see FR-001).
* **FR-010**: System MUST log every sign-in attempt.
- **FR-003**: Users MUST be able to reset their password; this reuses FR-002's lock rules.

Mentioning **FR-099** here is only a reference, not a definition.

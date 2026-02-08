# Flow Example

```md
# Flow: User Onboarding

## Trigger
User signs in for the first time.

## Sequence
1. API checks existing profile.
2. Client opens onboarding form.
3. API persists onboarding answers.

## Success Path
Profile is marked as completed.

## Failure Modes
- Validation errors on required fields.
- Persistence failure from database outage.
```

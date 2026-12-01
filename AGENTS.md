# Public release documentation

- Use the next patch version for adjustments to existing provider features. For example, a TimeSlots update on 0.16.0 becomes 0.16.1.
- Keep the public provider changelog focused on changes Terraform users observe and actions they can take.
- Never include internal AZExecute API/worker deployment instructions, rollout order, API contract implementation details, or database migration notes in the public changelog.
- Keep internal operational release notes under `AZExecute/docs/` in the parent repository, outside the public provider changelog.

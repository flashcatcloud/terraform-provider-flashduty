## 0.1.2

BUG FIXES:

* `flashduty_channel`, `flashduty_route`, `flashduty_schedule`: preserve server-side `false` and `0` values on read instead of coercing them to `null` (affecting `group.all_equals_required`, `group.time_window`, `cases[].fallthrough`, `layers[].fair_rotation`, `layers[].mask_continuous_enabled`, `layers[].restrict_mode`, `layers[].handoff_time`, and `notify.advance_in_time`), with matching schema defaults so explicitly configured zero values converge cleanly without perpetual plan diffs.
* `provider`: strip query parameters and userinfo from `*url.Error` transport diagnostics so sensitive URL components are not exposed in Terraform error output.
* `flashduty_escalate_rule`, `flashduty_schedule`: mark `webhooks[].settings` as `sensitive` in the resource schema so webhook URLs, tokens, and signing secrets are redacted from plan and apply output.

ENHANCEMENTS:

* `provider`: send `app_key` in the `Fd-App-Key` HTTP request header instead of the `?app_key=` URL query parameter.

## 0.1.1

BUG FIXES:

* `flashduty_template`: `team_id = 0` (move a template back to account scope) now reaches the API. The field was dropped from the update payload whenever it was zero, so the template stayed on its team and every subsequent plan re-proposed the same change.

ENHANCEMENTS:

* `flashduty_template`: the update payload now always carries every channel body the provider manages, plus `description`, including when they are empty. `POST /template/update` now applies a partial update — a field the request omits keeps its stored value — so an always-present payload is what makes `""` mean "clear this channel" and keeps the resource converging on the declared configuration. Channels the provider does not model (currently `voice`) are left untouched by design.

## 0.1.0

Initial release:

* **New Provider:** `flashduty` - Terraform provider for managing Flashduty resources via API
* **New Resource:** `flashduty_team` - Manage teams
* **New Resource:** `flashduty_member_invite` - Invite members to the account
* **New Resource:** `flashduty_channel` - Manage collaboration spaces with alert grouping and flap detection
* **New Resource:** `flashduty_schedule` - Configure on-call schedules with rotation rules
* **New Resource:** `flashduty_incident` - Create and manage incidents programmatically
* **New Resource:** `flashduty_escalate_rule` - Define alert escalation rules with layered notification
* **New Resource:** `flashduty_silence_rule` - Configure alert silence rules during maintenance
* **New Resource:** `flashduty_inhibit_rule` - Set up alert inhibition based on conditions
* **New Resource:** `flashduty_field` - Define custom metadata fields for incidents
* **New Resource:** `flashduty_route` - Configure alert routing for shared integrations
* **New Resource:** `flashduty_template` - Manage notification templates across channels
* **New Resource:** `flashduty_alert_pipeline` - Define alert processing pipeline rules (transform, drop, inhibit)
* **New Data Source:** `flashduty_team` - Look up a team by ID
* **New Data Source:** `flashduty_teams` - List teams with filtering
* **New Data Source:** `flashduty_channel` - Look up a channel by ID
* **New Data Source:** `flashduty_channels` - List channels with filtering
* **New Data Source:** `flashduty_member` - Look up a member by ID
* **New Data Source:** `flashduty_members` - List members with filtering
* **New Data Source:** `flashduty_field` - Look up a custom field by ID
* **New Data Source:** `flashduty_fields` - List custom fields
* **New Data Source:** `flashduty_route` - Look up routing rules by integration ID
* **New Data Source:** `flashduty_route_history` - Look up route change history
* **New Data Source:** `flashduty_template` - Look up a notification template by ID
* **New Data Source:** `flashduty_templates` - List notification templates with filtering
* **New Data Source:** `flashduty_alert_pipeline` - Look up alert pipeline rules by integration ID

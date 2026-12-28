---
name: neetocal
description: >
  Manage NeetoCal calendar events, bookings, meetings, and scheduling from the command line.
  Use when the user asks about their calendar, scheduling, bookings, availabilities, or
  meetings managed through NeetoCal.
---

## Prerequisites

Run `neetocal doctor` to check authentication and connectivity.
If not authenticated, run `neetocal login`.

## Authentication & multi-subdomain

Credentials for every logged-in subdomain are stored together in
`~/.config/neetocal/auth.json`. A command that talks to the API picks which
subdomain to use by these rules:

- 0 subdomains authenticated → every credential-using command errors with
  "Not authenticated. Run 'neetocal login' to authenticate.".
- 1 subdomain authenticated → that one is the implicit default; `--subdomain`
  may be omitted.
- 2+ subdomains authenticated → **`--subdomain <name>` is required** on every
  credential-using command, including `doctor`. The error lists every
  authenticated subdomain so the agent can offer a choice.

`login` / `logout` / `whoami` have dedicated behavior:

| Command | Behavior |
|---|---|
| `neetocal login --subdomain <name>` | Adds or refreshes the entry for `<name>`. No flag → prompts for the subdomain. |
| `neetocal logout --subdomain <name>` | Removes that one entry. |
| `neetocal logout --all` | Removes every entry. |
| `neetocal logout` (no flag) | Removes the only entry if exactly one is logged in; errors if multiple. |
| `neetocal whoami` | Lists every logged-in account. Marks the entry `(default)` when exactly one. |
| `neetocal whoami --subdomain <name>` | Shows just that one. |

## Global flags (persistent on every command)

| Flag | Purpose |
|---|---|
| `--subdomain <name>` | Select which logged-in subdomain the command targets. Required when multiple are logged in. |
| `--json` | Force JSON envelope output even on a TTY. |
| `--quiet` | Emit only the raw payload — no envelope, no breadcrumbs. For action commands (create/update), emits just the resource identifier; `delete` emits `success`. Designed for scripting. |
| `--toon` | Emit TOON (Token Optimized Output Notation). Preferred for feeding list/show/slots output back to an LLM; ~30–60% fewer tokens than JSON. |

Precedence if multiple are set: `--toon` > `--quiet` > `--json` > pretty.

## Output modes & response envelope

**Pretty (default on a TTY)** — tables for arrays, key-value for objects,
breadcrumbs appended. Not intended for machine consumption.

**JSON envelope** (non-TTY, or `--json`):
```json
{
  "data": <resource body>,
  "breadcrumbs": [{ "label": "List", "command": "neetocal meetings list" }],
  "pagination": {
    "current_page_number": 1,
    "total_pages": 10,
    "total_records": 250
  }
}
```
`breadcrumbs` is omitted when empty. `pagination` is present only for list
commands.

**Quiet** (`--quiet`) — `data` contents only, no envelope. For action
commands `PrintQuiet` unwraps a single-key wrapper and prints the first of
`sid` / `id` / `name`. For `delete` it prints `success`.

**TOON** (`--toon`) — same data as JSON, re-encoded into TOON. Shape is
equivalent but whitespace/keys are compressed. Parse by re-reading keys as
you would JSON.

### Resource wrapping

API responses usually wrap the body under a resource key:
`{"meeting": { ... }}`, `{"bookings": [ ... ], "pagination": { ... }}`.
The CLI preserves the wrapper in JSON/TOON mode. In `--quiet` mode the
wrapper is unwrapped for identifier extraction.

### Pagination

List commands accept `--page` (1-indexed) and `--page-size` (max 100).
The envelope's `pagination` field always exposes:
`current_page_number`, `total_pages`, `total_records`. Agents should loop
by incrementing `--page` until `current_page_number == total_pages`.

## Discovery

The full, always-accurate command tree (including any flags added after
this skill was built) is available as JSON:

```bash
neetocal commands
```

Each catalog entry has `command`, `description`, optional `flags` (with
`name`, `type`, `default`, `description`, `required`), and `subcommands`.
Use this whenever a user asks about a flag or command not covered below.

## Command reference

Required flags are marked with `*`. All list commands also accept
`--page` / `--page-size`, except `bookings emails list`, `bookings sms-messages list`,
`bookings whatsapp-messages list`, `bookings webhook-deliveries list` and
`meetings email-templates list`, which return one capped list and take no page flags.

### Meetings

| Command | Positional | Flags |
|---|---|---|
| `meetings list` | — | `--host-email`, `--search` |
| `meetings show` | `<sid>` | — |
| `meetings create` | — | `--name*`, `--slug*`, `--hosts*` (csv emails), `--kind` (default `one_on_one`, which uses only the first host; pass e.g. `round_robin` or `multihost` for more hosts), `--spot` (e.g., `zoom`), `--duration*` (minutes, int), `--description`, booking window flags (below), cancellation flags (below), `--json-file` |
| `meetings update` | `<sid>` | `--name`, `--slug`, `--description`, `--hosts` (csv emails, optional — omit to keep current hosts), `--kind`, `--spot`, `--duration` (int), booking window flags (below), cancellation flags (below), `--json-file` (partial) |
| `meetings delete` | `<sid>` | — |
| `meetings slots` | `<meeting-sid>` | `--year*` (int), `--month*` (int 1-12), `--day` (int), `--time-zone*`, `--host-email` (only that host's slots on a round-robin or multi-host meeting), `--override-availability` (every future time, including times outside availability; host or admin only), `--duration` (int minutes; must be one of the meeting's durations), `--add-on-service-ids` (csv; their time is added to the slot) |
| `meetings unavailable-slots` | `<meeting-sid>` | `--year*` (int), `--month*` (int 1-12), `--time-zone*`, `--day` (int), `--host-email`, `--duration` (int minutes). Host or admin only. Explains why times are blocked |
| `meetings slots check` | `<meeting-sid>` | `--date*` (`YYYY-MM-DD`), `--time*` (`HH:MM` or `HH:MM AM/PM`), `--time-zone` (defaults to your own time zone), `--duration` (int minutes), `--add-on-service-ids` (csv). Says whether that exact start time can be booked, with the reasons and each host's availability |
| `meetings email-templates list` | `<meeting-sid>` | — Shows each email template of the meeting, whether it is on and where it comes from; no page flags |
| `meetings one-off-links create` | `<meeting-sid>` | `--notes` (internal notes for the team, plain text; copied to the booking made through the link) (`meetings one-off-link` still works but is deprecated and takes no notes) |
| `meetings one-off-links list` | `<meeting-sid>` | `--status` (`active` default = not yet booked, `used` = booked, `all` = also closed links) |
| `meetings one-off-links delete` | `<meeting-sid> <slug>` | — Closes an unused link so it can't be booked; a used link can't be closed |
| `meetings booking-limits show` | `<meeting-sid>` | — |
| `meetings booking-limits update` | `<meeting-sid>` | `--json-file` (`{"booking_limits": [...]}`, replaces all limits) or `--clear` |
| `meetings durations list` | `<meeting-sid>` | — |
| `meetings durations show` | `<meeting-sid> <id>` | — |
| `meetings durations create` | `<meeting-sid>` | `--duration*` (int), `--is-default` (bool) |
| `meetings durations update` | `<meeting-sid> <id>` | `--duration`, `--is-default` (partial; `--is-default=false` is refused on the default duration: set another one as default instead) |
| `meetings durations delete` | `<meeting-sid> <id>` | — The default duration can't be deleted: set another one as default first |
| `meetings add-on-services list` | `<meeting-sid>` | — |
| `meetings add-on-services show` | `<meeting-sid> <id>` | — |
| `meetings add-on-services create` | `<meeting-sid>` | `--name*`, `--description`, `--duration` (extra minutes, int), `--position` (int, from 1), `--price` (e.g. `25.00`; `0` is free) |
| `meetings add-on-services update` | `<meeting-sid> <id>` | same as create (partial) |
| `meetings add-on-services delete` | `<meeting-sid> <id>` | — |
| `meetings spots list` | `<meeting-sid>` | — |
| `meetings spots show` | `<meeting-sid> <id>` | — |
| `meetings spots create` | `<meeting-sid>` | `--spot*`, `--is-default`, `--phone-number`, `--location`, `--custom-text` |
| `meetings spots update` | `<meeting-sid> <id>` | same as create (partial; `--is-default=false` is refused on the default spot: set another one as default instead) |
| `meetings spots delete` | `<meeting-sid> <id>` | — |
| `meetings calendar-preferences show` | `<meeting-sid> <integration>` (`google_calendar`, `outlook`, `icloud`) | — |
| `meetings calendar-preferences update` | `<meeting-sid> <integration>` | `--override-calendars`, `--event-add-calendar-ids` (csv, in order), `--override-conflict-check-calendars`, `--conflict-check-calendar-ids` (csv), `--busy-statuses` (csv, Outlook only), `--override-event-layout`, `--summary-type`, `--custom-summary`, `--body`, `--event-color` (Google only), `--json-file` (partial) |

**Response shapes**

- `meetings list` → `{"data": {"meetings": [{"sid","name","slug","kind","duration","spot","host_email",…}], "pagination":…}}`.
- `meetings show` → `{"data": {"meeting": {"sid","name","slug","description","kind","duration","spot","hosts":[…], "availability_id",…}}}`.
- `meetings create|update` → `{"data": {"meeting": {…}}}`. `--quiet` prints the `sid` only.
- `meetings delete` → empty body (204). `--quiet` prints `success`.
- `meetings slots` → `{"data": {"slots": [{"date":"YYYY-MM-DD","start_time":"HH:MM","end_time":"HH:MM"}…]}}`. With `--override-availability` each slot also has `is_available` and `already_overridden` (another overridden booking already takes it).
- `meetings one-off-links create` → `{"data": {"one_off_link": {"slug","url"}}}`.
- `meetings one-off-links list` → `{"data": [{"slug","url","notes","status" (active/used/deleted),"booking_id","created_at"}], "pagination":…}`. `notes` and `booking_id` are `null` for a used link whose booking you may not open. `delete` returns the closed link.
- `meetings booking-limits show|update` → `{"data": {"meeting_sid", "booking_limits": [{"period","limit","limits_by_weekday":[{"days":["Monday",…],"limit"}]}]}}`.
- `meetings calendar-preferences show|update` → `{"data": {"calendar_preference": {"integration","override_calendars","event_add_calendars":[{"id","name","is_primary","is_editable"}],"override_conflict_check_calendars","conflict_check_calendars":[…],"busy_statuses","override_event_layout","summary_type","custom_summary","body","event_color","available_calendars":[…]}}}`. Pick calendar IDs from `available_calendars`: these are the host's calendars, and the list is empty unless the meeting is one-on-one and you may manage that host's calendars. `update` changes only the flags passed. Turn a switch off with `--override-calendars=false`, and clear a list with `--event-add-calendar-ids ""`. Calendar overrides work only on one-on-one meetings, and read-only calendars (`is_editable: false`) can't receive events. `summary_type` is one of `host_and_client`, `client_and_host`, `meeting_name` or `custom` (`custom` needs `--custom-summary`). Group meetings allow only `meeting_name` and `custom`, and keep `--override-event-layout` on.

**Booking window flags** (`meetings create|update`, only flags you pass are sent):
`--lead-time` (minutes), `--lead-time-in-business-days` (needs a lead time in whole days, a multiple of 1440; setting a partial-day `--lead-time` alone turns it off), `--schedulable-range-type` (`indefinite`, `number_of_days_into_the_future`, `number_of_business_days_into_the_future`, `date_range`), `--schedulable-days` (with `number_of_days_into_the_future`), `--schedulable-business-days` (with `number_of_business_days_into_the_future`), `--start-date` / `--end-date` (`YYYY-MM-DD`, with `date_range`; on a link already using a date range you can pass just one). A range flag that doesn't match the range type is rejected.

**Cancellation flags** (`meetings create|update`, `meeting-templates create|update`, only flags you pass are sent):

- `--booking-modification-allowed=true|false` — whether clients can cancel or reschedule at all. `false` overrides the two below.
- `--client-cancellation-allowed=true|false`, `--client-rescheduling-allowed=true|false`. Write the value with `=`.
- `--cancellation-lead-time`, `--rescheduling-lead-time` (int minutes before the start; `1440` = one day). They limit clients only, not cancellations and reschedules made with this CLI.
- Users need the "manage cancellation and rescheduling" permission to pass any of these.

**Booking limits** cap how many bookings a team member or a meeting takes. Each limit has a `period` (`day`, `week`, `month`, or `total` for meetings only) and either a `limit` or `limits_by_weekday` (different limits for different days, `day` period). `update` replaces the whole set: read the current limits with `show`, change them, and send the full list back.

### Bookings

| Command | Positional | Flags |
|---|---|---|
| `bookings list` | — | `--host-email`, `--client-email`, `--type` (`upcoming`/`past`/`cancelled`/`incomplete`), `--sorting-key` (`created_at`/`starts_at`), `--sorting-order` (`asc`/`desc`), `--search` (min 3 chars; matches client name/email/sid, meeting name, host name/email and form answers, e.g. `acme.com`), `--meeting-sid`, `--starts-after` / `--starts-before` (ISO 8601 datetime or `YYYY-MM-DD`), `--parent-booking-id` (only bookings created together with this booking, such as pre-bookings) |
| `bookings show` | `<id>` | — |
| `bookings create` | — | `--meeting-slug*`, `--email` (required unless the meeting identifies clients by phone; pass `--email` or `--phonenumber`), `--phonenumber` (international format; required when the meeting identifies clients by phone), `--name*`, `--slot-date*` (YYYY-MM-DD), `--slot-start-time*` (HH:MM), `--time-zone*`, `--preferred-meeting-spot`, `--override-availability` (book outside the meeting's availability; host or admin only), `--host-email` (host to assign on a multi-host meeting; needs `--override-availability` unless clients can choose the host), `--metadata` (JSON object, e.g. `'{"source":"crm"}'`; not counted in Popular channels), `--utm-source` (where the client came from, e.g. `linkedin`; counted in Reports > Popular channels), `--form-responses` (JSON object keyed by question field code), `--add-on-service-ids` (csv), `--reserve-slot` (reserve a paid meeting's slot until the client pays), `--send-payment-link` (default true; `--send-payment-link=false` to skip), `--confirm-without-payment` (confirm a paid booking without a payment link; the payment stays pending; not with `--reserve-slot`; needs the skip-payment permission), `--payment-received-via` (`online`/`cash`; records a payment already collected; needs `--confirm-without-payment`), `--transaction-id` (required with `--payment-received-via online`), `--payment-notes`, `--discount-code` (checked like on the booking page; needs `fee_id` in `--metadata`; a full-fee code confirms the booking and ignores `--reserve-slot`) |
| `bookings update` | `<id>` | `--status` (`cancelled`/`approved`/`rejected`), `--cancel-reason`, `--rejection-reason`, `--slot-date`, `--slot-start-time`, `--time-zone`, `--reschedule-reason`, `--preferred-meeting-spot` (only with `--slot-date`/`--slot-start-time`), `--meeting-outcome-id` (pass `""` to clear the outcome), `--name`, `--phonenumber`, `--metadata` (JSON object, used when rescheduling), `--email` (reschedule reuses the existing booking's client details; pass `--name`/`--email` only to override), `--override-availability` (reschedule outside the meeting's availability; host or admin only; keeps the current host), `--host-email` (change the host; repeat for every host of a multi-host booking; confirmed upcoming bookings with a client email only; emails the client, and the new host unless the meeting's confirmation emails are off; can't be combined with other changes) (all partial — only flags the user sets are sent) |
| `bookings payments create` | `<booking-id>` | `--payment-provider*`, `--identifier`, `--discount-code`, `--idempotency-key` (a retried request returns the same payment), `--amount` and `--currency` (cash only, for a meeting with no cash price; e.g. `150.00` `USD`), `--tip-value` (float percent), `--tip-is-custom` |
| `bookings payments update` | `<booking-id> <payment-id>` | `--payment-provider*`, `--status*` (`successful`/`rejected`), `--notes`, `--vpa-address` (UPI VPA the payment was received on), `--performer-id` (team member confirming the payment; ignored when logged in as a user) |
| `bookings count` | — | `--host-email` (main host only, like `bookings list`; `--group-by host` still counts a booking for every host), `--client-email`, `--type`, `--statuses` (csv), `--search`, `--meeting-sid`, `--meeting-name` (part of a name, deleted meetings too), `--starts-after`, `--starts-before`, `--ends-after`, `--period` (`today`, `this_week`, `last_month`...), `--time-zone`, `--group-by` (`status`/`type`/`host`/`meeting`/`day`/`week`/`month`). Returns totals, not a list |
| `bookings refunds create` | `<booking-id>` | `--refund-percentage*` (int 1-100), `--idempotency-key` (a retried request returns the same refund) |
| `bookings activities list` | `<booking-id>` | `--keys` (csv of activity keys), `--page`, `--page-size`. Created, rescheduled and cancelled history |
| `bookings emails list` | `<booking-id>` | — Emails sent for the booking and their delivery status. Shows at most 40; no page flags |
| `bookings sms-messages list` | `<booking-id>` | — SMS messages sent for the booking. Shows at most 40; no page flags; errors when SMS logs are off |
| `bookings whatsapp-messages list` | `<booking-id>` | — WhatsApp messages sent for the booking. Shows at most 40; no page flags |
| `bookings webhook-deliveries list` | `<booking-id>` | — Webhook deliveries made for the booking and the webhooks that could receive them. Shows at most 20; no page flags |

**Response shapes**

- `bookings list` → `{"data": {"bookings": [{"id","status","starts_at","ends_at","time_zone","host_email","client_email","meeting_name",…}], "pagination":…}}`.
- `bookings show` → `{"data": {"booking": {"id","status","starts_at","ends_at","client":{…},"host":{…},"meeting":{…},…}}}`.
- `bookings create|update` → `{"data": {"booking": {…}}}`. `--quiet` prints the booking `id`. The booking has `is_overridden`; with `--override-availability` it also has `bypassed_rules`, the availability rules that were skipped.

### Team members

| Command | Positional | Flags |
|---|---|---|
| `team-members list` | — | `--email` |
| `team-members show` | `<id>` | — |
| `team-members create` | — | `--emails*` (csv), `--organization-role` (when omitted, new members become `Standard` and active members keep their role), `--invited-by`, `--send-invitation-email` (bool), `--json-file` |
| `team-members update` | `<id>` | `--email`, `--first-name`, `--last-name`, `--time-zone`, `--organization-role`, `--json-file` (partial) |
| `team-members delete` | `<id>` | — |
| `team-members slots` | — | `--emails*` (csv), `--duration*` (minutes, int), `--start-date*` (YYYY-MM-DD), `--end-date*` (YYYY-MM-DD, at most 31 days after start), `--time-zone*` |
| `booking-limits show` | — | `--email` (team member; defaults to you) |
| `booking-limits update` | — | `--email`, `--json-file` (`{"booking_limits": [...]}`, replaces all limits) or `--clear` |

**Response shapes**

- `booking-limits show|update` → `{"data": {"email", "booking_limits": [...]}}`, same limit shape as `meetings booking-limits`.
- `team-members slots` → `{"data": {"slots": [{"starts_at":"2026-10-06T10:00:00-04:00","ends_at":"2026-10-06T10:45:00-04:00"}…]}}`. Each slot is a start time when every listed person is free for the whole duration. Not paginated.

### Availabilities

| Command | Positional | Flags |
|---|---|---|
| `availabilities list` | — | `--emails` (csv) |
| `availabilities show` | `<id>` | — |
| `availabilities create` | — | `--email*`, `--name*`, `--time-zone`, `--json-file` (contains `periods` and `overrides` — required for non-trivial cases) |
| `availabilities update` | `<id>` | `--name`, `--json-file` (partial) |

The default working hours have no owner and never change. When you have no
schedule of your own and update the default one, you get your own copy with the
change: use the `id` in the response from then on.

`periods` / `overrides` JSON example:
```json
{
  "periods": [
    {"wday": "monday",    "start_time": "09:00", "end_time": "17:00"},
    {"wday": "tuesday",   "start_time": "09:00", "end_time": "17:00"}
  ],
  "overrides": [
    {"date": "2026-04-20", "start_time": "00:00", "end_time": "00:00", "disabled": true}
  ]
}
```

### Meeting templates

| Command | Positional | Flags |
|---|---|---|
| `meeting-templates list` | — | `--host-email`, `--search` |
| `meeting-templates show` | `<id>` | — |
| `meeting-templates create` | — | `--name*`, `--slug*`, `--hosts` (csv), `--kind`, `--spot`, `--duration*` (int), cancellation flags (see `meetings`), `--json-file` |
| `meeting-templates update` | `<id>` | `--name`, `--slug`, cancellation flags (see `meetings`), `--json-file` (partial) |
| `meeting-templates delete` | `<id>` | — |

### Automation rules

| Command | Positional | Flags |
|---|---|---|
| `automation-rules list` | — | — |
| `automation-rules create` | — | `--event*` (e.g., `booking_confirmed`, `booking_cancelled`), `--name`, `--json-file*` (contains `meeting_ids` and `actions`) |
| `automation-rules delete` | `<id>` | — |

Typical `--json-file` payload:
```json
{
  "meeting_ids": ["mtg_abc", "mtg_def"],
  "actions": [
    {"type": "send_email", "template_id": "tmpl_123"},
    {"type": "add_to_calendar"}
  ]
}
```

### Holidays

| Command | Positional | Flags |
|---|---|---|
| `holidays list` | — | `--search`, `--from-date` (YYYY-MM-DD; recurring holidays are always included), `--to-date` (YYYY-MM-DD), `--include-disabled` |

A signed-in person needs the permission to manage holidays to list them.

A holiday blocks every host for the whole day unless the host's availability has a date override for it.

### Meeting outcomes

| Command | Positional | Flags |
|---|---|---|
| `meeting-outcomes list` | — | `--search` (not paginated) |
| `meeting-outcomes show` | `<id>` | — |
| `meeting-outcomes create` | — | `--name*`, `--color*` (`blue`/`orange`/`gray`/`red`/`yellow`/`violet`/`pink`/`teal`/`cyan`/`green`) |
| `meeting-outcomes update` | `<id>` | `--name`, `--color` (partial) |
| `meeting-outcomes delete` | `<id>` | — |

Set an outcome on a booking with `bookings update <id> --meeting-outcome-id <id>`.

Hand a booking to another team member with `bookings update <id> --host-email <email>`. For a multi-host booking, pass `--host-email` once for each host it should have. The API refuses a client's booking in a group session, whose clients share one host: change the session's host in NeetoCal.

### Blocked emails

| Command | Positional | Flags |
|---|---|---|
| `blocked-emails list` | — | `--search` (matches the address as typed, so Gmail dots and `+tags` do not matter), `--page`, `--page-size` |
| `blocked-emails show` | `<id>` | — |
| `blocked-emails create` | — | `--emails*` (comma-separated), `--note` |
| `blocked-emails update` | `<id>` | `--note*` (pass `""` to clear) |
| `blocked-emails delete` | `<id>` | — |

A blocked email cannot book a meeting or buy a package. Emails are stored lowercased without `+tags` (and without dots for Gmail). `create` skips emails that are already blocked and returns every requested email.

### Prefill tokens

| Command | Positional | Flags |
|---|---|---|
| `prefill-tokens create` | — | `--data` (JSON object keyed by question field code) or `--json-file` (path to such an object); pass exactly one |

Returns a token. Append it to a booking link as `?prefill_token=<token>` to open the form already filled in.

### Packages & discount codes

| Command | Positional | Flags |
|---|---|---|
| `packages list` | — | `--page`, `--page-size` |
| `packages show` | `<id>` | — |
| `packages purchases list` | `<package-id>` | `--page`, `--page-size` |
| `packages purchases show` | `<package-id> <purchase-id>` | — |
| `discount-codes create` | — | `--code*`, `--kind*` (`percentage`/`fixed`), `--value*` (float), `--meeting-ids` (csv), `--expires-at` (ISO date) |

The default `packages list` table shows the package type (`limit_by`: `bookings` or
`duration`), booking allowance (`total_bookings`), and validity in days after
purchase (`code_expiry_in_days`). The default `packages purchases list` table
shows the effective deadline (`code_expires_at`). Add `--json` to any package or
purchase list/show command to see all fields, or `--verbose` in an interactive
terminal to expand each list record instead of using a table.

- `code_validity_applies_to: booking_date`: clients must book by the deadline,
  but the meeting can take place later.
- `code_validity_applies_to: meeting_date`: clients must book by the deadline
  and the meeting must start by it.
- A host can override a purchase's deadline. `code_expires_at` is the effective
  deadline returned by the API, including any override; `null` means no deadline.

### Intro pages

| Command | Positional | Flags |
|---|---|---|
| `intro-pages list` | — | `--search` (title or slug), `--page`, `--page-size` |
| `intro-pages show` | `<id>` | — Includes the page's sections, scheduling links and packages |
| `intro-pages create` | — | `--title*`, `--slug*`, `--description`, `--profession` (built-in list only, default `others`; see `--help`), `--set-as-root`, `--scheduling-links`, `--packages`, `--json-file` |
| `intro-pages update` | `<id>` | `--title`, `--slug`, `--description`, `--disabled` (`--disabled=false` turns it back on), `--set-as-root`, `--scheduling-links`, `--packages`, `--json-file` |
| `intro-pages delete` | `<id>` | — The homepage cannot be deleted |
| `intro-pages clone` | `<id>` | — |
| `intro-pages publish` | `<id>` | — Makes the draft live for visitors |
| `intro-pages settings show` | `<intro-page-id>` | — SEO and access control |
| `intro-pages settings update-seo` | `<intro-page-id>` | `--title`, `--title-suffix`, `--description`, `--keywords` (csv, replaces), `--allow-search-engine-crawl`, `--json-file` |
| `intro-pages settings update-access-control` | `<intro-page-id>` | `--auth` (`no`/`basic`/`email`/`session`/`invited`), `--password`, `--allowed-keywords` (csv), `--invite-emails` (csv), `--send-invitation-email` (default true), `--json-file` |
| `intro-pages sections add` | `<intro-page-id>` | `--kind*` (`header`, `hero`, `about`, `services`, `gallery`, `video`, `teams`, `testimonials`, `faq`, `map`, `footer`...), `--after-section-id` (default: end of the page) |
| `intro-pages sections update` | `<intro-page-id> <section-id>` | `--properties` (JSON object, replaces the content) or `--json-file`, `--enabled` (`--enabled=false` hides it) |
| `intro-pages sections delete` | `<intro-page-id> <section-id>` | — |
| `intro-pages sections duplicate` | `<intro-page-id> <section-id>` | — |
| `intro-pages sections move` | `<intro-page-id> <section-id>` | `--position*` (starts at 1) |

`--scheduling-links` and `--packages` take comma-separated meeting SIDs or package IDs, or a JSON array that also sets each card's badge and description, e.g. `'[{"sid":"abc123","badge":"Popular","card_description":"Free intro call"}]'`. On `update` they replace the page's lists. A page needs at least one scheduling link or package.

- `create` sets the page up for the profession and publishes it.
- Section changes go to the draft. Run `intro-pages publish` only when the person asks; visitors see the changes right away.
- The scheduling and packages sections cannot be hidden or deleted.
- `sections update --properties` replaces the section's content: start from the section in `intro-pages show` and change what you need. Images on other sites are copied into NeetoCal.
- `update-access-control --invite-emails` emails every new invitee unless `--send-invitation-email=false`. It needs `--auth invited`.

### Payments & refunds

| Command | Positional | Flags |
|---|---|---|
| `payments list` | — | `--from-time`, `--to-time` (ISO 8601 datetime or `YYYY-MM-DD`), `--status` (default `successful`), `--type` (`booking`/`package_purchase`), `--meeting-sid`, `--page`, `--page-size` |
| `refunds list` | — | `--from-time`, `--to-time` (ISO 8601 datetime or `YYYY-MM-DD`), `--status` (default `successful`), `--type` (`booking`/`package_purchase`), `--meeting-sid`, `--page`, `--page-size` |

Use these for payment reports over a date range. `--from-time` is inclusive and `--to-time` is exclusive. Each payment lists its refunds and `refunded_amount`; each refund includes the refunded payment. Refunds that are not successful yet are filtered by when they were requested. `--meeting-sid` returns booking payments only. Users with only "view own payments" get payments of the bookings they host.

### Hosts, calendar connections, revenue & WhatsApp usage

| Command | Positional | Flags |
|---|---|---|
| `hosts list` | — | `--search`, `--emails` (csv), `--page`, `--page-size`. Use it to find a host's email before filtering bookings or meetings |
| `calendar-connections list` | — | `--emails` (csv), `--page`, `--page-size`. Whether each team member's Google Calendar, Outlook and iCloud is `connected`, `needs_reconnecting` or `not_connected`, including people who host no meeting yet. Users who can't manage all hosts see only themselves |
| `reports revenue` | — | `--period` (`this_month`, `last_month`...), `--start-date`, `--end-date` (`YYYY-MM-DD`), `--time-zone`, `--group-by` (`overall` default, `host`, `meeting`, `client`, `package`), `--meeting-name`, `--package-name`. Default window is the last 30 days |
| `whatsapp-usage show` | — | — Free allowance, remaining balance, monthly usage and purchased packs |

`bookings count`, `reports revenue`, `whatsapp-usage show` and `meetings slots check` return one object, not a list: read the fields from `data`. `reports revenue` with `--group-by overall` has `revenue`, `refunds`, `paid_bookings_count`, `free_bookings_count` and `conversion_rate`; the other groupings have `rows`. The booking log commands (`emails`, `sms-messages`, `whatsapp-messages`, `webhook-deliveries`) also return `total_count`, a flag such as `more_emails_exist` when the cap cut the list, and a link to the full log in NeetoCal; use `--json` to read them.

### Diagnostics & IDE setup

| Command | Purpose |
|---|---|
| `doctor` | Auth check + API reachability + version. Uses `--subdomain` when multiple are logged in. |
| `version` | Print CLI version / commit / build date. |
| `update` | Update the CLI to the latest version (auto-detects brew / shell / PowerShell install). |
| `commands` | Emit the full command/flag catalog as JSON. |
| `setup claude` | Install NeetoCal plugin into Claude Code (`plugin.json`, hooks, this SKILL.md). |
| `setup cursor` / `windsurf` / `copilot` / `gemini` / `codex` | Write NeetoCal rule files into the current project directory; re-run after an upgrade to refresh them. |

## Common workflows

### Authenticate into a new tenant without losing the current one
```bash
neetocal login --subdomain acme      # first tenant (becomes default)
neetocal meetings list               # works — only one logged in
neetocal login --subdomain beta      # add a second tenant
neetocal meetings list               # errors: --subdomain required
neetocal meetings list --subdomain acme --toon
```

### Book a slot end-to-end
```bash
# 1. Find the meeting's slug / sid
neetocal meetings list --search "demo" --toon

# 2. Pull available slots for a month (or specific day)
neetocal meetings slots mtg_abc123 --year 2026 --month 5 --day 15 \
  --time-zone "America/New_York" --toon

# 3. Create the booking using a slot from step 2
neetocal bookings create \
  --meeting-slug demo \
  --name "John Doe" \
  --email john@example.com \
  --slot-date 2026-05-15 \
  --slot-start-time 10:00 \
  --time-zone "America/New_York" --quiet
# → prints booking id on stdout
```

### Bulk-approve pending bookings
```bash
neetocal bookings list --type incomplete --quiet \
  | jq -r '.bookings[].id' \
  | xargs -I {} neetocal bookings update {} --status approved --quiet
```

### Reschedule a confirmed booking
```bash
neetocal bookings update bkg_123 \
  --slot-date 2026-05-22 \
  --slot-start-time 14:00 \
  --time-zone "America/New_York" \
  --reschedule-reason "Client conflict" --quiet
```

### Book or reschedule outside availability
Only a host of the meeting or an admin can do this. Past times are still refused, and a host can't have two overridden bookings at the same time.
```bash
# Times that can be booked with the override (taken ones show already_overridden)
neetocal meetings slots mtg_abc123 --year 2026 --month 10 --day 5 \
  --time-zone "America/New_York" --override-availability --toon

neetocal bookings create --meeting-slug product-demo \
  --name "Eve Smith" --email eve@example.com \
  --slot-date 2026-10-05 --slot-start-time 20:00 \
  --time-zone "America/New_York" --override-availability

neetocal bookings update bkg_123 --slot-date 2026-10-05 --slot-start-time 21:00 \
  --time-zone "America/New_York" --override-availability --quiet
```

### Confirm a paid booking without a payment link
Needs the skip-payment permission. Without `--payment-received-via`, the payment stays pending until it is marked as paid.
```bash
# Payment already collected online
neetocal bookings create --meeting-slug paid-consult \
  --name "Eve Smith" --email eve@example.com \
  --slot-date 2026-10-05 --slot-start-time 10:00 --time-zone "America/New_York" \
  --metadata '{"fee_id":"fee_123"}' --confirm-without-payment \
  --payment-received-via online --transaction-id TXN-42 --payment-notes "Paid by UPI"

# With a discount code (a full-fee code confirms the booking on its own)
neetocal bookings create --meeting-slug paid-consult \
  --name "Eve Smith" --email eve@example.com \
  --slot-date 2026-10-05 --slot-start-time 11:00 --time-zone "America/New_York" \
  --metadata '{"fee_id":"fee_123"}' --discount-code SAVE50 --reserve-slot
```

### Find bookings for a domain in a date range
```bash
neetocal bookings list --search acme.com \
  --starts-after 2026-10-01 --starts-before 2026-11-01 --toon
```

### Count one meeting's bookings last month
```bash
neetocal bookings list --meeting-sid product-demo --type past \
  --starts-after 2026-09-01 --starts-before 2026-10-01 --json \
  | jq '.pagination.total_records'
```

### Find a common free slot for several people
```bash
neetocal team-members slots \
  --emails oliver@example.com,sam@example.com \
  --duration 45 --start-date 2026-10-05 --end-date 2026-10-09 \
  --time-zone "America/New_York" --toon
```

### Find out why a meeting has no slots
```bash
neetocal meetings unavailable-slots mtg_abc123 --year 2026 --month 10 \
  --time-zone "America/New_York" --json | jq '.data[] | {date, day_reasons, blocked}'
neetocal holidays list --from-date 2026-10-01 --to-date 2026-10-31
```

### Slots for a longer duration
```bash
neetocal meetings slots mtg_abc123 --year 2026 --month 10 --day 21 \
  --time-zone "America/New_York" --duration 60
```

### Record a cash payment
```bash
neetocal bookings payments create bkg_123 --payment-provider cash
# add --amount 150.00 --currency USD when the meeting has no price
neetocal bookings payments update bkg_123 <payment-id> --payment-provider cash --status successful
```

### Cancel with a reason
```bash
neetocal bookings update bkg_123 --status cancelled --cancel-reason "No longer needed" --quiet
```

### Run a report across multiple tenants
```bash
for sub in acme beta gamma; do
  echo "=== $sub ==="
  neetocal bookings list --subdomain "$sub" --type upcoming --quiet \
    | jq '.bookings | length'
done
```

### Create a one-off meeting link
```bash
neetocal meetings one-off-links create mtg_abc123 --notes "VIP client, asked for a demo"
```

### Close a one-off link sent by mistake
```bash
neetocal meetings one-off-links list mtg_abc123
neetocal meetings one-off-links delete mtg_abc123 one-off-3beb5227df5c
```

### Limit a team member to 2 bookings on Mondays and 10 a week
```bash
cat > limits.json <<'JSON'
{"booking_limits": [
  {"period": "day", "limits_by_weekday": [{"days": ["Monday"], "limit": 2}]},
  {"period": "week", "limit": 10}
]}
JSON
neetocal booking-limits update --email oliver@example.com --json-file limits.json
```

### Only take bookings within a date range, 2 business days ahead
```bash
neetocal meetings update mtg_abc123 --schedulable-range-type date_range \
  --start-date 2026-12-03 --end-date 2026-12-21 --lead-time 2880 --lead-time-in-business-days
```

### Send a meeting's bookings to a specific calendar
```bash
# 1. Find the host's calendar IDs
neetocal meetings calendar-preferences show mtg_abc123 google_calendar --toon

# 2. Add booking events to those calendars and check only one of them for conflicts
neetocal meetings calendar-preferences update mtg_abc123 google_calendar \
  --override-calendars --event-add-calendar-ids "<work-id>,<personal-id>" \
  --override-conflict-check-calendars --conflict-check-calendar-ids "<work-id>"
```

### Provision an availability from JSON
```bash
neetocal availabilities create \
  --email alice@co.com --name "Work Hours" --time-zone "America/New_York" \
  --json-file periods.json --quiet
```

### Pick the right output mode

| Goal | Flag |
|---|---|
| Show a list/show/slots result to the user or feed it back to the LLM | `--toon` |
| Pipe an identifier into another command or into `jq` | `--quiet` |
| Produce a machine-readable payload (with pagination metadata) | `--json` |
| Interactive TTY browsing | no flag |

A member without org-wide booking access sees only the bookings they host (and the ones they booked when their role allows) in `bookings list`, `bookings show` and `team-members slots`.

## Error surface

Every command exits non-zero on failure and writes a single-line message to
stderr. Common errors the agent should expect:

- `Not authenticated. Run 'neetocal login' to authenticate.` — empty credential store.
- `Multiple subdomains authenticated (acme, beta); specify --subdomain.` — pick one.
- `Not authenticated for "foo". Authenticated subdomains: acme, beta.` — bad `--subdomain`.
- `required flag(s) "xxx" not set` (from cobra) — missing required flag.
- API errors come through with the server's message body; inspect the
  JSON envelope (or the `--quiet` payload) for `error` / `errors` / `notice`
  keys and any suggestions the API returns.

## Conventions

- Dates: `YYYY-MM-DD`. Times: `HH:MM` (24-hour). Time zones: IANA names (`America/New_York`).
- IDs: `meetings` uses short IDs (`sid`); `bookings`, `availabilities`,
  `packages`, `discount-codes`, `meeting-templates`, `automation-rules`,
  `intro-pages` use `id`. `PrintQuiet` picks whichever is present.
- For any flag or field not covered above, `neetocal commands` is
  authoritative.

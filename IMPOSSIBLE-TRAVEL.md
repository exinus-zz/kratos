# Session impossible travel heuristics

Ory Kratos can optionally flag suspicious "impossible travel" patterns when
activating sessions. This is a **non-blocking** heuristic – it only adds
telemetry to traces and does not change authentication or authorization
decisions.

Configuration keys (all optional):

* `session.impossible_travel.enabled` (bool)
  * Default: `false` (detection disabled).
  * When set to `true`, Kratos evaluates location and timing between the last
    two devices on a session.
* `session.impossible_travel.max_speed_kmh` (float)
  * Maximum effective travel speed in km/h between two authentications.
  * If `0`, speed-based detection is effectively disabled.
* `session.impossible_travel.min_distance_km` (float)
  * Minimum distance in kilometers that must be covered between two
    authentications before detection is evaluated. This helps filter out
    local movement and GeoIP jitter.
* `session.impossible_travel.min_time_diff` (duration)
  * Minimum time difference between two authentications before detection is
    evaluated. The value is interpreted as a Go duration string (for example
    `"5m"`, `"10m"`).

Notes:

* Coordinates are derived from Cloudflare geolocation headers
  (`Cf-Iplatitude`, `Cf-Iplongitude`) when available and are only rough
  approximations of the client’s location.
* Fast, pure math used to determine distance (Haversine distance)
* When the heuristic flags suspicious activity, it annotates the active
  session span with attributes such as `session.impossible_travel.flagged`,
  `session.impossible_travel.distance_km`, and
  `session.impossible_travel.speed_kmh`.
* The feature is designed to be low-risk and observability-only by default.
  Future versions may add stronger actions (for example, challenges or
  policy hooks) on top of these signals.

## TODO

* Expose impossible-travel signals as structured logs and metrics, in addition to OTEL span attributes.
* Add configuration and plumbing for policy actions (for example, step-up authentication or session revocation) when a high-risk event is detected.
* Add more unit tests and integration tests that cover edge cases (for example, missing coordinates, identical locations, clock skew).
* Document operational guidance and example dashboards/alerts for impossible travel in the public documentation site.
* Alternative, simpler heuristic: use only `Cf-Ipcity` and `Cf-Ipcountry` headers and the existing `Device.Location` field to detect rapid switches between distant cities/countries without relying on geo-coordinates.
* Impossible Travel check could be located in its own package, or together with other session security oriented features.

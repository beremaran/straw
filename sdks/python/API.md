# API boundary

`straw.Client` owns Control REST requests, retries, receipts, and response/error types. `straw.egress` owns worker
identity, registration, heartbeats, NATS subjects, assignments, streams, credit/backpressure, cancellation, and the
decoded-request runtime. Generated messages and signing helpers come only from `straw-protos`.

`Request.routing` accepts optional tags, country, region, IP type, and sticky-session ID hints. Control validates the
values and uses them as hard constraints for routing-rule and worker-capability selection.

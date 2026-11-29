# Experiment 39 — Alertmanager Configuration Validation and Reload Safety

## Objective
Validate Alertmanager configuration and verify safe rejection of invalid configuration and reload of valid configuration.

## Tests and Results

### 1. Live configuration validation
- `amtool check-config`: SUCCESS
- Prometheus configuration: SUCCESS
- Prometheus alert rules: 6 rules found and valid.
- Alertmanager, Prometheus and webhook services: active.

### 2. Invalid configuration rejection
- Created a temporary configuration with an invalid duration.
- `amtool check-config` rejected it.
- Live configuration SHA-256 checksum remained unchanged.
- All services remained active.

### 3. Valid configuration reload
- Sent SIGHUP to Alertmanager.
- Service remained active.
- Main PID remained unchanged.
- Readiness endpoint returned `OK`.
- Webhook receiver remained active.

## Conclusion
PASS — Configuration validation, invalid configuration rejection, and in-process reload were verified without disrupting the live services.

## Limitations
- Tested local Alertmanager configuration and reload in the Colima VM.
- Did not test a full VM failure or persistent configuration rollback.

# Changelog

All notable changes to the **Bon** project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-08-04

### Added
- Initial release of the **Bon (Bus of Nodes)** event bus library for the Dataist ecosystem.
- Core architecture (Ports & Adapters) with standard interfaces (`Publisher`, `Subscriber`, `EventBus`).
- Standardized event message model (`Event`) along with built-in validation mechanisms.
- In-memory event bus implementation (`inmemory.go`) for unit testing and local development without external brokers.
- NATS infrastructure adapter (`nats.go`) with full support for connection management.
- Resilient offline local buffer to queue messages during network outages and flush them automatically upon reconnection.
- Smart retry mechanism featuring Exponential Backoff to handle transient network and broker failures gracefully.
- Comprehensive usage examples (`pkg/examples/main.go`) to demonstrate NATS integration.
- Standardized project documentation (`README.md`, `CHANGELOG.md`, `LICENSE`, and `.gitignore`).
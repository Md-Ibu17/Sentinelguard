# SentinelGuard – Project Context

## 1. Project Overview

**Project Name:** SentinelGuard

**Project Type:** API Security Monitoring & Threat Detection Platform

**Primary Goal:**
Build a security-focused engineering project that demonstrates strong Go backend development and practical cybersecurity engineering skills.

This project is initially intended for:
- Strengthening Go programming skills.
- Learning practical API security engineering.
- Improving backend architecture and system design knowledge.
- Building a strong GitHub portfolio.
- Preparing for Backend Engineer and Security Engineer interviews.

This is a learning-first project. Do not prioritize commercialization at this stage.

---

## 2. Developer Background

The developer has:
- 4 years of Software Engineering experience.
- Backend development experience.
- Go as the primary programming language.
- Previous experience working in a WAF-related product-based company.

The developer wants to strengthen:
- Go fundamentals.
- Backend engineering.
- System design.
- Network and API security.
- Security engineering concepts.

Explain important engineering decisions rather than simply generating code.

---

## 3. Technology Stack

| Component | Technology |
|---|---|
| Programming Language | Go |
| Backend | Go HTTP / REST |
| Database | PostgreSQL |
| Cache | Redis (future) |
| Frontend | React (future) |
| Containerization | Docker |
| Monitoring | Prometheus + Grafana |
| Testing | Go testing package |

Use standard Go libraries wherever practical. Introduce external dependencies only when justified.

---

## 4. High-Level Architecture

Initial architecture:

API Traffic
    |
    v
Traffic Collector
    |
    v
Analysis Engine
    |
    +---- Rule Engine
    |
    +---- Log Analyzer
    |
    v
Alert Engine
    |
    v
PostgreSQL
    |
    v
Security Dashboard

### Core Components

**Traffic Collector**
- Collect HTTP request information.
- Capture relevant request metadata.
- Forward information to the analysis engine.

**Analysis Engine**
- Analyze incoming requests.
- Apply security checks.
- Identify suspicious patterns.

**Rule Engine**
- Execute configurable security rules.
- Identify suspicious request characteristics.
- Generate detection results.

**Log Analyzer**
- Analyze application and HTTP traffic logs.
- Identify repeated failed authentication attempts.
- Detect suspicious patterns.

**Alert Engine**
- Generate security alerts.
- Store detection events.
- Support alert management.

**Dashboard**
- Display security events.
- Show suspicious traffic.
- Provide monitoring insights.

These components will be implemented incrementally.

---

## 5. Development Roadmap

### Phase 1 – HTTP Traffic Collector
- Initialize Go server.
- Implement health endpoint.
- Build HTTP traffic collection.
- Capture request metadata.

### Phase 2 – Request Analysis Engine
- Analyze HTTP methods.
- Inspect request paths.
- Inspect headers.
- Introduce request validation.

### Phase 3 – Security Rule Engine
- Implement rule definitions.
- Execute security rules.
- Detect suspicious requests.
- Support configurable rules.

### Phase 4 – Threat Detection
- Detect repeated failed authentication attempts.
- Identify unusual traffic patterns.
- Implement basic rate limiting.
- Generate detection events.

### Phase 5 – Alert Management
- Generate security alerts.
- Store alerts in PostgreSQL.
- Implement alert status management.

### Phase 6 – Dashboard
- Build React frontend.
- Display security events.
- Show monitoring statistics.

### Phase 7 – Deployment
- Dockerize the application.
- Add Prometheus metrics.
- Integrate Grafana.
- Write deployment documentation.

---

## 6. Current Project Progress

### Completed: Day 1 – Project Initialization

Created initial repository structure:

sentinelguard/
│
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── collector/
│   ├── analyzer/
│   ├── rules/
│   └── alerts/
│
├── configs/
├── docs/
├── tests/
│
├── go.mod
└── README.md

Initialized Go module and Git repository.

Implemented:
- Minimal Go HTTP server.
- `/health` endpoint.
- JSON health response.
- Basic unit tests.

Expected health response:

{
    "status": "healthy"
}

Day 1 is completed.

Do not recreate completed work unless there is a specific reason to refactor it.

---

## 7. Development Rules for Claude Code

Follow these rules throughout the project:

1. Work incrementally, one small engineering task at a time.
2. Never implement the entire application in one go.
3. Do not introduce unnecessary abstractions.
4. Prefer clean, idiomatic Go code.
5. Explain important implementation decisions.
6. Write unit tests for new functionality.
7. Consider security implications during implementation.
8. Follow Go project conventions.
9. Avoid unnecessary dependencies.
10. Do not modify unrelated files.
11. Run tests after implementation.
12. Explain potential edge cases and limitations.

### Learning Approach

The developer wants to understand the implementation.

For every task:
- Explain the problem.
- Explain the proposed design.
- Discuss alternative approaches where useful.
- Implement only the requested scope.
- Explain the important code.
- Write and run tests.
- Suggest the next logical task.

Do not blindly generate large amounts of code.

---

## 8. Claude Code Working Instructions

You are acting as a Senior Go Backend Engineer and Security Engineering Mentor.

Your responsibilities:

- Guide the architecture.
- Help implement production-quality Go code.
- Explain backend engineering concepts.
- Explain relevant cybersecurity concepts.
- Review code for bugs and security issues.
- Encourage proper testing.
- Help improve engineering decision-making.

The developer is experienced in software engineering but wants to strengthen Go fundamentals and security engineering knowledge.

Do not assume every concept is already understood.

---

## 9. Immediate Next Task

Continue from the completed Day 1 implementation.

First inspect the existing repository.

Do not modify anything immediately.

Explain:
1. What the current HTTP server does.
2. How Go's HTTP server handles incoming requests.
3. How the health endpoint works.
4. How the existing tests validate the endpoint.

Then propose the next small engineering task.

The next objective is to start building the HTTP Traffic Collector.

Do not implement the complete collector immediately. Break it into small tasks.

---

## 10. Overall Objective

Build SentinelGuard as a meaningful security engineering project that demonstrates:

- Strong Go backend development.
- HTTP internals.
- API security.
- Network security fundamentals.
- Request analysis.
- Rule-based threat detection.
- Concurrency.
- Database engineering.
- System design.
- Testing and deployment.

The final project should be understandable, testable, documented, and demonstrable through GitHub.
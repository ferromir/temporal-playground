# Temporal Workflow Migration Strategies

This project demonstrates 6 different strategies for migrating long-running Temporal workflows in Go. Each strategy is implemented with working examples that you can run and test locally.

## Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- Basic understanding of Temporal workflows

## Quick Start

### 1. Start Temporal Server

```bash
docker-compose up -d
```

This starts:
- Temporal Server (port 7233)
- Temporal UI (port 8080)
- PostgreSQL database

Wait about 30 seconds for all services to be ready.

### 2. Install Go Dependencies

```bash
go mod download
```

### 3. Start the Worker

In one terminal:

```bash
go run cmd/worker/main.go
```

You should see:
```
Worker started successfully!
Listening for workflows on task queue: migration-strategies
```

### 4. Run the Interactive Client

In another terminal:

```bash
go run cmd/client/main.go
```

This launches an interactive menu where you can demo each migration strategy.

### 5. View Workflows in Temporal UI

Open [http://localhost:8080](http://localhost:8080) in your browser to see workflows executing in real-time.

## Migration Strategies

### Strategy 1: Backwards-Compatible Workflow Changes

**Best for:** Small to medium changes in logic, adding parameters, altering branching logic.

**How it works:**
- Uses `workflow.GetVersion()` to branch between old and new logic
- Old workflows continue with old logic, new workflows use new logic
- Zero downtime, no user involvement needed

**Example:** Order processing workflow that adds fraud detection step

**Demo:**
1. Start the client and select option 1
2. Watch the workflow in Temporal UI
3. Notice how `GetVersion()` is used to conditionally include fraud detection

**Pros:**
- ✅ Zero downtime
- ✅ Automatic migration on replay
- ✅ No manual intervention

**Cons:**
- ❌ Code accumulates compatibility branches
- ❌ Not suitable for major refactors

### Strategy 2: Create New Workflow Version (V2)

**Best for:** Major logic changes where backward compatibility isn't feasible.

**How it works:**
- Keep old workflow code (V1) for existing workflows
- Create new workflow code (V2) for new workflows
- Both versions run simultaneously
- Old workflows complete naturally on V1

**Example:** Subscription billing that changes from flat-rate to tiered pricing

**Demo:**
1. Start the client and select option 2
2. Choose to start either V1 or V2
3. Start multiple workflows with different versions
4. Watch them run independently in Temporal UI

**Pros:**
- ✅ Clean separation of old and new logic
- ✅ No risk to existing workflows
- ✅ Simple to reason about

**Cons:**
- ❌ Existing V1s may run for months
- ❌ Maintain two codebases temporarily

### Strategy 3: Force Complete + Rerun-As-New

**Best for:** Major refactors, schema changes, or when replaying old history is impossible.

**How it works:**
- Workflow detects it's running old version
- Captures current state (checkpoint data)
- Calls `workflow.NewContinueAsNewError()` to restart with new workflow
- New workflow starts with clean history

**Example:** Data pipeline that migrates from old processing logic to optimized new logic

**Demo:**
1. Start the client and select option 3
2. Choose option 1 to start OLD workflow with auto-migration
3. Watch in Temporal UI as it processes one batch, then continues as NEW workflow
4. Notice the history reset

**Pros:**
- ✅ Resets history (prevents enormous histories)
- ✅ Allows major code changes
- ✅ Smooth automatic migration

**Cons:**
- ❌ Must implement state transfer logic
- ❌ Requires careful state mapping

### Strategy 4: External Migration Signal + Continue-As-New

**Best for:** Planned migrations triggered by operators (not automatic).

**How it works:**
- Workflow listens for "MigrateWorkflow" signal
- Operator sends signal when ready to migrate
- Workflow captures state at safe point (between batches)
- Uses `ContinueAsNew` to restart

**Example:** Marketing campaign that can be migrated mid-flight

**Demo:**
1. Start the client and select option 4
2. Choose option 1 to start a campaign workflow
3. Copy the workflow ID
4. Select option 2 and paste the workflow ID to send migration signal
5. Watch the workflow migrate in Temporal UI

**Pros:**
- ✅ Operational control over timing
- ✅ Can stagger migrations
- ✅ Migrate at safe points

**Cons:**
- ❌ Workflows must listen for signal
- ❌ Manual state transformation needed

### Strategy 5: Terminate + Start New

**Best for:** ONLY for workflows that can rebuild state from external storage.

**⚠️ WARNING:** This is dangerous! Only use for truly stateless workflows.

**How it works:**
- Terminate old workflow execution
- Reconstruct state from external database
- Start new workflow with reconstructed state

**Example:** Health check monitor that stores all state externally

**Demo:**
1. Start the client and select option 5
2. Choose option 1 to start a health check workflow
3. Let it run for a bit (performs several health checks)
4. Choose option 2 and enter the workflow ID
5. Watch it terminate and restart, continuing from external state

**Pros:**
- ✅ Very simple operationally
- ✅ No history or compatibility concerns

**Cons:**
- ❌ DANGEROUS if workflow has internal state
- ❌ May cause duplications or lost progress
- ❌ Only works for stateless workflows

### Strategy 6: Redesign for Easy Migrations (Best Practice)

**Best for:** New long-running workflows designed for easy future migrations.

**How it works:**
- Store all mutable state in external storage (database)
- Keep workflow logic minimal (orchestration only)
- Use `ContinueAsNew` frequently to keep histories short
- Business logic lives in activities and external storage

**Example:** Approval workflow with all state in external storage

**Demo:**
1. Start the client and select option 6
2. Watch the workflow process approvals one by one
3. Notice in Temporal UI how it uses `ContinueAsNew` after each approval
4. State is stored externally, workflow just orchestrates

**Pros:**
- ✅ Future migrations are trivial
- ✅ No long histories
- ✅ Easy to change business logic
- ✅ State survives workflow updates

**Cons:**
- ❌ Requires external storage setup
- ❌ More initial design effort

## Project Structure

```
temporal-playground/
├── docker-compose.yml           # Temporal server, UI, and Postgres
├── README.md                    # This file
├── go.mod                       # Go module definition
├── cmd/
│   ├── worker/
│   │   └── main.go              # Worker that registers all workflows
│   └── client/
│       └── main.go              # Interactive CLI
└── workflows/
    ├── strategy1/               # Backwards-Compatible Changes
    ├── strategy2/               # New Workflow Version (V2)
    ├── strategy3/               # Force Complete + Rerun-As-New
    ├── strategy4/               # External Signal Migration
    ├── strategy5/               # Terminate + Start New
    └── strategy6/               # Redesign Pattern
```

## Testing Each Strategy

Each workflow uses short timers (5-30 seconds) for quick testing. In production, these would be hours/days/weeks.

### Viewing Workflow Execution

1. Open Temporal UI: [http://localhost:8080](http://localhost:8080)
2. Click on a workflow to see:
   - Workflow history
   - Event timeline
   - Input/output data
   - Activity results

### Observing Migrations

For strategies that use migration (3 and 4):
- Watch the workflow history in Temporal UI
- Look for "ContinueAsNew" events
- Notice how the history resets

For Strategy 1:
- Look for `GetVersion` decisions in the workflow history
- See how version branching works

## Cleanup

### Stop All Services

```bash
docker-compose down
```

### Remove Volumes (Reset Database)

```bash
docker-compose down -v
```

## Key Takeaways

1. **Strategy 1** is preferred for minor changes - use `GetVersion()` liberally
2. **Strategy 2** is safest for major changes - run both versions simultaneously
3. **Strategy 3** is powerful for refactors - automatic migration with state transfer
4. **Strategy 4** gives operators control - manual migration at safe points
5. **Strategy 5** is dangerous - only for truly stateless workflows
6. **Strategy 6** is best practice - design workflows for easy future migrations

## Common Patterns

### When to Use GetVersion

```go
version := workflow.GetVersion(ctx, "change-id", workflow.DefaultVersion, 2)
if version == 2 {
    // new logic
} else {
    // old logic
}
```

### When to Use ContinueAsNew

```go
// Capture state
newInput := MyInput{
    State: currentState,
}

// Restart with new workflow
return workflow.NewContinueAsNewError(ctx, MyNewWorkflow, newInput)
```

### External State Pattern

```go
// Read state from external storage
state := externalDB.GetState(workflowID)

// Do minimal work
// ...

// Save state back
externalDB.SaveState(state)

// ContinueAsNew to keep history short
return workflow.NewContinueAsNewError(ctx, MyWorkflow, input)
```

## Troubleshooting

### Worker Can't Connect to Temporal

```
Unable to create Temporal client: connection refused
```

**Solution:** Make sure Temporal is running: `docker-compose ps`

### Workflow Not Starting

**Solution:** Ensure worker is running and listening on the correct task queue

### Can't See Workflows in UI

**Solution:**
1. Check Temporal UI is running: [http://localhost:8080](http://localhost:8080)
2. Ensure workflows are starting without errors

## Further Reading

- [Temporal Documentation](https://docs.temporal.io/)
- [Temporal Go SDK](https://github.com/temporalio/sdk-go)
- [Workflow Versioning Guide](https://docs.temporal.io/workflows#versioning)

## License

This is a demonstration project for educational purposes.

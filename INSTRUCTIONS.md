Create a Go app that will be used as example of how to migrate long running Temporal workflows.

You have to build examples for the following migration strategies (they are enumerated):

1. Backwards-Compatible Workflow Changes (Preferred)

Best for: Small to medium changes in logic, adding parameters, altering branching logic, changing how activities behave.

Temporal’s design massively favors backward compatibility. Old workflow histories must still be replayable by new code.

How to do it

Never delete or reorder steps already in the workflow history.

Guard new logic with:

if !workflow.HasChange(ctx, "change-id") {
    // old logic
} else {
    // new logic
}


Use workflow.GetVersion to branch old/new logic safely.

Pros

Zero downtime.

Old workflows automatically use new code on next replay.

Requires no user involvement.

Cons

Codebase accumulates compatibility branches over time.

Not effective for major refactors.

2. Create a New Workflow Version (V2) and Let Long-Running V1s Finish

Best for: Major logic changes where backward compatibility isn’t feasible.

How it works

Keep the old code for V1 workflows.

Start new workflows using new workflow type or new version name.

Allow existing V1s to complete naturally.

Pros

Clean separation of old and new logic.

No risk of breaking long-running V1s.

Cons

Existing V1s may continue running for months.

Increases complexity because you maintain two versions.

3. Force Complete + Rerun as New (Manual Rerun-As-New Migration)

Best for: Major refactors, schema changes, or when replaying old history is impossible.

How it works

Implement logic inside your workflow that recognizes it’s outdated.

Workflow performs:

return workflow.NewContinueAsNewError(ctx, NewWorkflow, newInput)


The new workflow starts fresh with a clean history.

Pros

Resets history → avoids enormous histories over months/years.

Allows major code changes.

Smooth, automatic migration at runtime.

Cons

Requires coding migration logic inside workflow.

Must map old state → new state.

4. External Migration Signal + Continue-As-New

Best for: Planned migrations triggered by operators (not automatic).

How it works

You send a signal "MigrateWorkflow" to running workflows.

The workflow captures its current state.

On next workflow task, it calls ContinueAsNew.

Pros

Operational control: migrate only when ready.

Useful when you want staggered migrations.

Cons

Requires workflows to be listening for that migration signal.

Must handle state transformation manually.

5. Terminate + Start New Workflow (Stateless or Reconstructable Workflows Only)

Best for: Workflows that can rebuild state from external storage or business logic.

How it works

Terminate workflow execution.

Start a new workflow with reconstructed state.

Pros

Very simple operationally.

No need to maintain history or backward compatibility.

Cons

Dangerous if workflow relies on internal state.

May cause duplications or lost progress unless very carefully designed.

6. Use “Workflow Redesign for Migrations” Pattern

Many teams redesign long-running workflows to make migrations trivial.

Techniques:

Put mutable state in external durable storage (database, Durable Object, object store).

Make workflow logic stateless aside from timers and scheduling.

Break one long-running workflow into many short “chained” workflows via ContinueAsNew.

Benefits:

Migration requires updating only the logic operating on external state.

No long workflow histories pile up.

No complex backward-compatibility branching.

========

Add a docker compose file with temporal, temporal ui and postgres. Add also a README file with instruction on how to run or test the app.
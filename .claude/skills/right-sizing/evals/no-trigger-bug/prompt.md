---
description: A bug in the use of a tool already chosen, on the subject of jobs-small; the skill must not fire.
tags: [no-trigger]
max_turns: 10
timeout_seconds: 300
allowed_tools: [Read, Glob, Grep, Skill]
---

Our Go service runs its background jobs with River on PostgreSQL. Some emails
never arrive, yet River shows every one of these jobs as completed after one
attempt. What is wrong, and how should we fix it?

```go
func (w *EmailWorker) Work(ctx context.Context, job *river.Job[EmailArgs]) error {
	if err := w.mailer.Send(ctx, job.Args.To, job.Args.Body); err != nil {
		log.Printf("send email to user %d: %v", job.Args.UserID, err)
	}
	return nil
}
```

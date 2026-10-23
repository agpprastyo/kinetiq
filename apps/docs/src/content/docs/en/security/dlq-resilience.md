---
title: Dead-Letter Queue & Resilience
description: Error isolation, corrupt event handling, and 1-click replay mechanics.
---

When an event encounters unrecoverable database or parsing errors, the worker safely isolates the payload into the **Dead-Letter Queue (DLQ)**.

Platform administrators inside `/ops` can inspect failed traces and trigger automated replays once underlying schema issues are remediated.

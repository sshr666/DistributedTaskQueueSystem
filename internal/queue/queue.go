package queue

// NO-VIBE
// Abstracts Redis Streams operations for enqueuing, dequeuing, and acknowledging tasks.
// Critical: ACK semantics, consumer group management, retry logic, and idempotency guarantees require careful reasoning.

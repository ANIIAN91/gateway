# Part 76 Summary

Queue safety improved. Go core can cancel pending jobs through `POST /queue/jobs/{id}/cancel` and CLI `queue cancel`; Queue UI exposes the pending-row cancel action. S3 Backup evidence enqueue is disabled until the S3 Backup Server Agent is ready, preventing the dedicated S3 workflow from adding more missing-config pending jobs.

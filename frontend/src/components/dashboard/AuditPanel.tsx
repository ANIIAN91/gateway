import type { AuditLog } from "../../api";
import { Badge } from "../ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";

export function AuditPanel({ logs }: { logs: AuditLog[] }) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Audit</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="overflow-x-auto">
          <div className="table-grid grid-cols-[120px_160px_140px_minmax(220px,1fr)_220px] border-b border-neutral-200 px-2 py-2 text-xs font-medium text-neutral-500">
            <span>Actor</span>
            <span>Action</span>
            <span>Decision</span>
            <span>Reason</span>
            <span>Created</span>
          </div>
          {logs.map((log) => (
            <div key={log.id} className="table-grid grid-cols-[120px_160px_140px_minmax(220px,1fr)_220px] border-b border-neutral-100 px-2 py-3 text-sm">
              <span>{log.actor}</span>
              <span className="truncate font-medium">{log.action}</span>
              <Badge tone={log.decision === "allow" ? "ok" : "risk"}>{log.decision}</Badge>
              <span className="truncate text-neutral-600">{log.reason}</span>
              <span className="text-neutral-500">{log.created_at}</span>
            </div>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}

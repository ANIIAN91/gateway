import { Plus, Trash2 } from "lucide-react";

import type { Task } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { Input } from "../ui/input";
import { taskStatusLabel, taskTone } from "./task-tone";

export function TasksPanel(props: {
  tasks: Task[];
  title: string;
  due: string;
  onTitle: (value: string) => void;
  onDue: (value: string) => void;
  onAdd: () => void;
  onDelete: (id: string) => void;
  busy: boolean;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Tasks</CardTitle>
      </CardHeader>
      <CardContent className="grid gap-4">
        <div className="grid gap-2 md:grid-cols-[1fr_240px_auto]">
          <Input value={props.title} onChange={(event) => props.onTitle(event.target.value)} placeholder="Task title" />
          <Input value={props.due} onChange={(event) => props.onDue(event.target.value)} placeholder="RFC3339 due_at" />
          <Button onClick={props.onAdd} disabled={props.busy}>
            <Plus className="h-4 w-4" aria-hidden="true" />
            Add
          </Button>
        </div>
        <div className="overflow-x-auto">
          <div className="table-grid grid-cols-[minmax(220px,1fr)_220px_220px_90px] border-b border-neutral-200 px-2 py-2 text-xs font-medium text-neutral-500">
            <span>Title</span>
            <span>Status</span>
            <span>Created</span>
            <span>Action</span>
          </div>
          {props.tasks.map((task) => (
            <div key={task.id} className="table-grid grid-cols-[minmax(220px,1fr)_220px_220px_90px] border-b border-neutral-100 px-2 py-3 text-sm">
              <span className="truncate font-medium">{task.title}</span>
              <Badge tone={taskTone(task.status)}>{taskStatusLabel(task.status)}</Badge>
              <span className="text-neutral-500">{task.created_at}</span>
              <Button type="button" variant="secondary" size="icon" onClick={() => props.onDelete(task.id)} disabled={props.busy} aria-label={`Delete ${task.title}`}>
                <Trash2 className="h-4 w-4" aria-hidden="true" />
              </Button>
            </div>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}

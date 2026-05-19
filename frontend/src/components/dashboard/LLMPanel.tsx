import { Send } from "lucide-react";

import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { Textarea } from "../ui/textarea";

export function LLMPanel(props: {
  prompt: string;
  reply: string;
  onPrompt: (value: string) => void;
  onSend: () => void;
  busy: boolean;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>LLM</CardTitle>
      </CardHeader>
      <CardContent className="grid gap-3">
        <Textarea value={props.prompt} onChange={(event) => props.onPrompt(event.target.value)} placeholder="Prompt" />
        <div>
          <Button onClick={props.onSend} disabled={props.busy}>
            <Send className="h-4 w-4" aria-hidden="true" />
            Send
          </Button>
        </div>
        {props.reply ? <pre className="whitespace-pre-wrap rounded-md bg-neutral-950 p-3 text-sm text-neutral-50">{props.reply}</pre> : null}
      </CardContent>
    </Card>
  );
}

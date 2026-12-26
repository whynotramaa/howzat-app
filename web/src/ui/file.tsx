import { type ReactNode, useRef, useState } from "react";
import { Button } from "./controls";
import { Icon } from "./icon";

export function FileDrop({
  accept,
  title,
  help,
  pick,
  busy,
  onFile,
}: {
  accept: string;
  title: ReactNode;
  help: string;
  pick: string;
  busy?: boolean;
  onFile: (file: File) => void;
}) {
  const input = useRef<HTMLInputElement>(null);
  const [over, setOver] = useState(false);
  const take = (files: FileList | null) => files?.[0] && onFile(files[0]);
  return (
    <section
      aria-label={pick}
      className={`hz-drop${over ? " over" : ""}`}
      onDragOver={(event) => {
        event.preventDefault();
        setOver(true);
      }}
      onDragLeave={() => setOver(false)}
      onDrop={(event) => {
        event.preventDefault();
        setOver(false);
        take(event.dataTransfer.files);
      }}
    >
      <Icon name="FilePlus" size={28} />
      <b>{title}</b>
      <span className="type-callout text-muted">{help}</span>
      <input
        ref={input}
        type="file"
        accept={accept}
        aria-label={pick}
        hidden
        onChange={(event) => {
          take(event.target.files);
          event.target.value = "";
        }}
      />
      <Button size="sm" busy={busy} onClick={() => input.current?.click()}>
        {pick}
      </Button>
    </section>
  );
}

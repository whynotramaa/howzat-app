import type { ReactNode } from "react";
import { Dither } from "./dither";

export function Moment({
  kind,
  stamp,
  children,
  onPick,
}: {
  kind: string;
  stamp: string;
  children: ReactNode;
  onPick?: () => void;
}) {
  const body = (
    <>
      <span className="tx">{children}</span>
      <Dither text={stamp} />
    </>
  );
  const look = `hz-moment ${kind}`;
  return onPick ? (
    <button type="button" className={look} onClick={onPick}>
      {body}
    </button>
  ) : (
    <div className={look}>{body}</div>
  );
}

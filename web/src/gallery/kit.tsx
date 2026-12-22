import type { ReactNode } from "react";
/** One specimen: its name, how it behaves, and the thing itself. */
export const Spec = ({ name, note, children, bare, list }: { name: string; note?: string; children: ReactNode; bare?: boolean; /** Rows already carry their own padding. */ list?: boolean }) => <section className="spec" id={name.toLowerCase().replace(/\W+/g, "-")}><header><h3 className="text-heading">{name}</h3>{note && <p className="text-ink3 pt-0.5">{note}</p>}</header><div className={bare ? "" : "stage"} data-list={list || undefined}>{children}</div></section>;
export const Row = ({ children, gap = 8 }: { children: ReactNode; gap?: number }) => <div className="flex flex-wrap items-center" style={{ gap }}>{children}</div>;
export const Stack = ({ children, gap = 16 }: { children: ReactNode; gap?: number }) => <div className="grid min-w-0" style={{ gap }}>{children}</div>;
export const Note = ({ children }: { children: ReactNode }) => <p className="text-label text-ink3">{children}</p>;

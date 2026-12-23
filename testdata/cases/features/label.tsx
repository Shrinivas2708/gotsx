import type { ReactNode } from "react";

// A component in another file, with a default and optional children.
export function Label({ text, tone = "plain", children }: { text: string; tone?: string; children?: ReactNode }) {
  if (text === "") return <>none{children}</>;
  return <span className={"label " + tone}>{text}{children}</span>;
}

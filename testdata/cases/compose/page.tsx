import { useState, type ReactNode } from "react";

function Card({ title, children }: { title: string; children: ReactNode }) {
  return <section><h2>{title}</h2>{children}</section>;
}

function Counter({ start }: { start: number }) {
  const [n, setN] = useState(start);
  return <button onClick={() => setN(n + 1)}>Count: {n}</button>;
}

export default function Compose({ start }: { start: number }) {
  return (
    <>
      <Card title="Counter"><Counter start={start} /></Card>
      <Card title="Text">plain <i>and</i> nested</Card>
    </>
  );
}

// Adjacent text gets a comment separator, and some values render as nothing.
export default function Text(p: { name: string; count: number; off: boolean; none: null; empty: string }) {
  return (
    <div>
      <p>Hello {p.name}, you have {p.count} items</p>
      <p>{p.name}{p.count}</p>
      <p>{p.off}{p.none}{undefined}</p>
      <p>{p.count && <b>yes</b>}{0 && <b>no</b>}</p>
      <p>a{p.empty}b</p>
      <p>{`template ${p.count}`}</p>
    </div>
  );
}

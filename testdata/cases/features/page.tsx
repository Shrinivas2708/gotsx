import { useEffect, useState } from "react";
import { Label } from "./label";

type Item = { label: string; n: number };
type Group = { name: string; open: boolean; items: Item[] };
type Props = {
  title: string; sub: string | null; score: number; count: number; on: boolean; admin: boolean;
  limit: number | null; tags: string[]; nums: number[]; groups: Group[];
};

const MAX = 10;
const Status = ({ on, count }: { on: boolean; count: number }) => {
  if (on && count > 2) return <b>busy</b>;
  if (!on) {
    return "off";
  } else if (count) return <i>{count}</i>;
  return null;
};

export default function Features(props: Props) {
  const { title, sub, score, count, on, admin, limit, tags, nums } = props;
  const [open, setOpen] = useState(on);
  const total = score * 2 + count / 4 - 1;
  const word = count === 1 ? "item" : "items";
  useEffect(() => { document.title = title; });

  return (
    <main id="main" className={on ? "on" : "off"} data-on={on} aria-label={sub} hidden={count > 5} title={title}>
      {title}{sub}{count}
      {on ? title : sub}{score} text {title}{title}
      <p>{on && title}{admin && count}{count && word}{title && "t"}{score && "s"}</p>
      <p>{total} {total.toFixed(1)} {score.toFixed(0)} {`${count} of ${MAX}: ${word}`} {-score}</p>
      <p style={{ width: count, opacity: score, color: "red", marginTop: 0, padding: on ? 1 : 2 }} />
      <a href={title} onClick={() => setOpen(!open)}>{open ? "close" : "open"}</a>
      <Status on={on} count={count} />after
      <Label text={title}>{admin && "!"}{sub}</Label>
      <Label text="fixed" tone="loud" />
      <Label text={title + count}><hr />{limit}</Label>
      {tags.map(tag => tag)}{tags.map((tag, i) => <em key={i}>{i}{tag}</em>)}
      {nums.map(n => n)}
      {tags.length} tags{tags.length > 0 && on || admin ? <br /> : null}
      <ul>
        {props.groups.map((g, i) => (
          <li key={i} className="group">
            {g.name}
            {g.open
              ? <ol>{g.items.map(item => <Label key={item.n} text={item.label}>{item.n}{count}</Label>)}</ol>
              : g.items.length + " hidden"}
          </li>
        ))}
      </ul>
    </main>
  );
}

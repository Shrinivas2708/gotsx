import { useState } from "react";
import "./style.css";

type Todo = { id: number; text: string; done: boolean };

function Counter({ start }: { start: number }) {
  const [count, setCount] = useState(start);
  return <button onClick={() => setCount(count + 1)}>Clicked {count} times</button>;
}

export default function Home({ name, start, todos }: { name: string; start: number; todos: Todo[] }) {
  return (
    <main>
      <h1>Hello {name}!</h1>
      <ul>
        {todos.map(t => <li key={t.id} className={t.done ? "done" : "open"}>{t.text}</li>)}
      </ul>
      <Counter start={start} />
      <p><a href="/about">About</a></p>
    </main>
  );
}

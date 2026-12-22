type Item = { id: number; name: string; price: number; stock: number };

function Row({ item }: { item: Item }) {
  return (
    <li className="row" style={{ padding: 8 }}>
      <a href={"/p/" + item.id}>{item.name}</a> <b>{item.price.toFixed(2)}</b>
      {item.stock > 0 ? <span>In stock: {item.stock}</span> : <em>Sold out</em>}
    </li>
  );
}

export default function Shop({ title, items }: { title: string; items: Item[] }) {
  return (
    <main>
      <h1>{title}</h1>
      <ul>{items.map(item => <Row key={item.id} item={item} />)}</ul>
    </main>
  );
}

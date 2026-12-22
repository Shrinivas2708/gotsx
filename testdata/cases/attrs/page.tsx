// React renames, drops and normalizes attributes on the server.
export default function Attrs(p: { url: string; on: boolean; label?: string }) {
  return (
    <form className="a b" data-id={7} aria-hidden={p.on} title={p.label}>
      <label htmlFor="x" tabIndex={0}>Name</label>
      <input id="x" type="text" defaultValue={p.url} disabled={p.on} readOnly={false} />
      <input type="checkbox" defaultChecked={p.on} />
      <a href={p.url} style={{ marginTop: 4, lineHeight: 1.5, backgroundColor: "red", opacity: 0 }}>go</a>
      <br />
      <button onClick={() => {}}>Save</button>
    </form>
  );
}

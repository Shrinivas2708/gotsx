// Rewrites every golden file from real React and JavaScript.
import { build } from "esbuild";
import { readFileSync, readdirSync, writeFileSync } from "node:fs";
import { fileURLToPath, pathToFileURL } from "node:url";
import { createElement } from "react";
import { renderToString } from "react-dom/server";

const testdata = new URL("../testdata/", import.meta.url);
const here = fileURLToPath(new URL(".", import.meta.url));

for (const name of readdirSync(new URL("cases/", testdata)).sort()) {
  const dir = new URL(`cases/${name}/`, testdata);
  const outfile = `${here}node_modules/.gotsx/${name}.mjs`;
  await build({
    entryPoints: [fileURLToPath(new URL("page.tsx", dir))],
    outfile, bundle: true, format: "esm", platform: "node", jsx: "automatic",
    // Keep one copy of React: the page must share it with the renderer.
    external: ["react", "react/jsx-runtime"],
    define: { "process.env.NODE_ENV": '"production"' },
  });
  const { default: Page } = await import(pathToFileURL(outfile).href);
  const props = JSON.parse(readFileSync(new URL("props.json", dir), "utf8"));
  writeFileSync(new URL("want.html", dir), renderToString(createElement(Page, props)) + "\n");
}

const pairs = (file, list) =>
  writeFileSync(new URL(file, testdata), "[\n" + list.map(p => "  " + JSON.stringify(p)).join(",\n") + "\n]\n");

const texts = ["", "plain", "a & b", "<script>", "\"double\" 'single'", "&amp;", "नमस्ते 👋", "line\nbreak", "a\u00a0b"];
pairs("text.json", texts.map(s => [s, renderToString(createElement("p", null, s)).slice(3, -4)]));

const numbers = ["0", "-0", "1", "-1.5", "0.1", "1.37", "100", "123456789", "0.000001", "0.0000001", "1.5e-7", "1e-10",
  "1.25e-300", "1e20", "123456789012345680000", "1e21", "1.5e21", "-1e21", "1e100", "9007199254740993", "5e-324",
  "1.7976931348623157e308", "0.30000000000000004", "NaN", "Infinity", "-Infinity"];
pairs("numbers.json", numbers.map(s => [s, String(Number(s))]));

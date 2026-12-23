// Opens the running example in Chrome. Usage: node test.mjs http://localhost:8080
import assert from "node:assert/strict";
import { chromium } from "playwright-core";

const url = process.argv[2] ?? "http://localhost:8080";
const browser = await chromium.launch({ channel: process.env.CHROME ? undefined : "chrome", executablePath: process.env.CHROME });
try {
  const page = await browser.newPage();
  const problems = [];
  page.on("pageerror", e => problems.push(e.message)); // React reports hydration errors here
  page.on("console", m => m.type() === "error" && problems.push(m.text()));
  page.on("response", r => r.status() >= 400 && !r.url().endsWith("/favicon.ico") && problems.push(`${r.status()} ${r.url()}`));

  const name = `<b>"O'Neil" & नमस्ते</b></script>`;
  await page.goto(`${url}/?name=${encodeURIComponent(name)}`, { waitUntil: "networkidle" });
  assert.equal(await page.title(), `Hello ${name}`);
  assert.equal(await page.textContent("h1"), `Hello ${name}!`);
  assert.equal(await page.locator("li").count(), 3);
  await page.getByRole("button").click();
  await page.getByRole("button").click();
  assert.equal(await page.getByRole("button").textContent(), "Clicked 5 times");
  assert.match(await page.locator(".done").first().evaluate(e => getComputedStyle(e).textDecoration), /line-through/);

  await page.getByRole("link", { name: "About" }).click();
  await page.waitForLoadState("networkidle");
  assert.equal(await page.title(), "About");
  assert.deepEqual(problems.filter(p => !p.includes("favicon") && !p.includes("404 (Not Found)")), []);
  if (process.env.SCREENSHOT) {
    await page.goto(url, { waitUntil: "networkidle" });
    await page.screenshot({ path: process.env.SCREENSHOT });
  }
  console.log("ok");
} finally {
  await browser.close();
}

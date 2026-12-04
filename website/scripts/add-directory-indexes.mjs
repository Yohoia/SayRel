import { copyFile, mkdir, readdir } from "node:fs/promises";
import path from "node:path";

const outDir = path.resolve("out");
const entries = await readdir(outDir, { withFileTypes: true });

for (const entry of entries) {
  if (!entry.isFile() || !entry.name.endsWith(".html")) continue;
  if (entry.name === "index.html" || entry.name === "404.html") continue;

  const source = path.join(outDir, entry.name);
  const routeName = entry.name.slice(0, -5);
  const targetDir = path.join(outDir, routeName);
  const target = path.join(targetDir, "index.html");

  await mkdir(targetDir, { recursive: true });
  await copyFile(source, target);
  console.log(`Copied ${entry.name} -> ${routeName}/index.html`);
}

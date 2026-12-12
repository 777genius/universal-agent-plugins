import assert from "node:assert/strict";
import fs from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { test } from "node:test";

test("Node runtime docs use the literal public export even with a sibling directory", async (t) => {
  const runtime = fileURLToPath(new URL("../../../npm/plugin-kit-ai-runtime/", import.meta.url));
  const output = await fs.mkdtemp(path.join(os.tmpdir(), "uap-typedoc-"));
  t.after(() => fs.rm(output, { recursive: true, force: true }));
  const sibling = await fs.mkdtemp(path.join(runtime, "typedoc-sibling-"));
  t.after(() => fs.rm(sibling, { recursive: true, force: true }));
  await fs.writeFile(path.join(sibling, "index.d.ts"), "export interface UnrelatedDocsFixture {}\n");
  const previous = process.env.DOCS_TOOLS_ROOT;
  process.env.DOCS_TOOLS_ROOT = output;
  t.after(() => {
    if (previous === undefined) delete process.env.DOCS_TOOLS_ROOT;
    else process.env.DOCS_TOOLS_ROOT = previous;
  });
  const cwd = process.cwd();
  const { extractNodeRuntime } = await import("./node-runtime.mjs");
  const { pages } = await extractNodeRuntime();
  assert.equal(process.cwd(), cwd, "the concurrent docs pipeline must retain its working directory");
  for (const page of pages) {
    const committed = await fs.readFile(new URL("../../generated/" + page.relativePath.split(path.sep).join("/"), import.meta.url), "utf8");
    assert.equal(page.content, committed, page.relativePath);
  }
  const paths = pages.map((page) => page.relativePath.split(path.sep).join("/"));
  assert.ok(paths.includes("en/api/runtime-node/claudeapp.md"));
  assert.ok(paths.includes("en/api/runtime-node/codexapp.md"));
  assert.ok(pages.every((page) => !page.content.includes("UnrelatedDocsFixture")));
});

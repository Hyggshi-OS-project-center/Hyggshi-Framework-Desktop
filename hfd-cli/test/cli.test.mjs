import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, symlinkSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

import { goTooOld } from "../dist/cmd-doctor.js";
import { debianName } from "../dist/cmd-package.js";

const cli = fileURLToPath(new URL("../bin/hfd.mjs", import.meta.url));
const run = (args, options) => spawnSync(process.execPath, [cli, ...args], { encoding: "utf8", ...options });
const tmp = () => mkdtempSync(join(tmpdir(), "hfd-test-"));

test("new: default core and @hfd/react paths resolve from any directory", () => {
	const app = join(tmp(), "app");
	assert.equal(run(["new", "app"], { cwd: resolve(app, "..") }).status, 0);
	const core = readFileSync(join(app, "go.mod"), "utf8").match(/=> (\S+)/)[1];
	assert.ok(existsSync(resolve(app, core, "go.mod")), core);
	const pkg = JSON.parse(readFileSync(join(app, "frontend", "package.json"), "utf8"));
	assert.ok(existsSync(resolve(app, "frontend", pkg.dependencies["@hfd/react"], "package.json")));
});

for (const args of [["v", "--vue"], ["--template", "vue", "v"]]) {
	test(`new ${args.join(" ")} scaffolds Vue`, () => {
		const dir = tmp();
		assert.equal(run(["new", ...args], { cwd: dir }).status, 0);
		assert.ok(existsSync(join(dir, "v", "frontend", "src", "App.vue")));
	});
}

test("doctor fails when the toolchain is missing", () => {
	const bin = tmp();
	symlinkSync(process.execPath, join(bin, "node"));
	const r = run(["doctor", tmp()], { env: { PATH: bin, HOME: bin } });
	assert.equal(r.status, 1, r.stdout);
});

test("doctor compares Go versions", () => {
	assert.equal(goTooOld("go version go1.22.5 linux/amd64", "1.27"), true);
	assert.equal(goTooOld("go version go1.27.3 linux/amd64", "1.27"), false);
});

test("package names are valid for Debian", () => {
	assert.equal(debianName("My App"), "my-app");
	assert.equal(debianName("_Hyggshi: Code!"), "hyggshi-code");
	assert.equal(debianName("?"), "hfd-app");
});

// cmd-build.ts — `hfd build [dir]`
//
// Builds the frontend (if a build command is configured), then runs the Go
// build. Output lands wherever goBuild points (default build/bin/<module>).
import { spawnSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { runBindings } from "./cmd-bindings.js";
import { loadConfig, goEnv } from "./config.js";
// Codegen runs the app, so only do it for apps that actually use BindTyped.
function usesBindTyped(dir) {
    return readdirSync(dir).some((f) => f.endsWith(".go") && !f.endsWith("_test.go") && readFileSync(join(dir, f), "utf8").includes("BindTyped"));
}
export async function runBuild(dir) {
    const cfg = loadConfig(dir);
    // Bindings come first so the frontend build sees current types.
    if (usesBindTyped(cfg.appDir)) {
        // `go run` needs the go:embed directory, which a fresh clone may lack.
        const dist = join(cfg.frontendDir, "dist");
        if (cfg.frontendBuild && !existsSync(dist)) {
            mkdirSync(dist, { recursive: true });
            writeFileSync(join(dist, ".gitkeep"), "");
        }
        await runBindings(dir);
    }
    if (cfg.frontendBuild) {
        console.log(`▸ build frontend: ${cfg.frontendBuild}`);
        const r = spawnSync(cfg.frontendBuild, {
            cwd: cfg.frontendDir,
            stdio: "inherit",
            shell: true,
        });
        if (r.status !== 0)
            throw new Error("frontend build failed");
    }
    console.log(`▸ build app Go: ${cfg.goBuild}`);
    const r2 = spawnSync(cfg.goBuild, {
        cwd: cfg.appDir,
        stdio: "inherit",
        shell: true,
        env: goEnv(),
    });
    if (r2.status !== 0)
        throw new Error("Go build failed");
    console.log("✓ build done");
}

// cli.ts — command dispatch for the hfd CLI.
//
// Source lives in TypeScript (ts/), compiled to dist/ with tsc. The published
// entry bin/hfd.mjs only imports dist/cli.mjs, so end users never need the
// dev toolchain (runtime stays zero-dependency, node built-ins only).
import { runBindings } from "./cmd-bindings.js";
import { runBuild } from "./cmd-build.js";
import { runDev } from "./cmd-dev.js";
import { runNew } from "./cmd-new.js";
import { runDoctor } from "./cmd-doctor.js";
import { runPackage } from "./cmd-package.js";
const HELP = `
hfd — CLI for the Hyggshi Framework Desktop

Commands:
  hfd bindings [dir]   Generate type-safe TS bindings from Go (BindTyped),
                       reads the schema via 'HFD_CODEGEN=bindings go run .'
  hfd build [dir]      Build the frontend, then the Go binary → build/bin/
  hfd dev    [dir]     Run dev server (vite...) + wire HFD_DEV_URL
  hfd new    <name> [--react|--vue] [--core path]
                       Scaffold a fresh HFD project (default: react + vite)
  hfd doctor [dir]     Check the build environment (Go/node/GTK/WebKitGTK/tray)
  hfd package [dir]    Build + assemble an installable .deb (usr/bin + .desktop)
  hfd help             Show this help

Configure via 'hfd.json' in the project dir:
  {
    "app":    { "dir": "." },
    "frontend": { "dir": "frontend", "dev": "npm run dev",
                  "build": "npm run build", "port": 5173 },
    "bindingsDir": "frontend/src/hfd",
    "goBuild": "go build -o build/bin/app ."
  }
`;
export async function main(argv) {
    if (argv[0] === "new") {
        const rest = argv.slice(1);
        const valueFlags = ["--template", "--core"];
        const name = rest.find((a, i) => !a.startsWith("-") && !valueFlags.includes(rest[i - 1] ?? ""));
        const flag = (n) => {
            const i = rest.indexOf(n);
            return i >= 0 ? rest[i + 1] : undefined;
        };
        const shorthand = rest.includes("--vue") ? "vue" : "react";
        const template = flag("--template") ?? shorthand;
        const corePath = flag("--core");
        if (!name) {
            console.error("hfd new needs <name> — usage: hfd new myapp --template react");
            process.exit(1);
        }
        await runNew(name, { template, corePath });
        return;
    }
    const [cmd, dir = "."] = argv;
    switch (cmd) {
        case "bindings":
            await runBindings(dir);
            break;
        case "build":
            await runBuild(dir);
            break;
        case "dev":
            await runDev(dir);
            break;
        case "doctor":
            process.exitCode = runDoctor(dir);
            break;
        case "package":
            await runPackage(dir);
            break;
        case "help":
        case "--help":
        case "-h":
        case undefined:
            console.log(HELP.trim());
            break;
        default:
            throw new Error(`unknown command: ${cmd} (try 'hfd help')`);
    }
}

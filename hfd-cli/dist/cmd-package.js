// cmd-package.ts — `hfd package [dir]`
//
// Build the app, then assemble an installable .deb (usr/bin + a
// .desktop launcher). Uses dpkg-deb; no other deps.
import { spawnSync } from "node:child_process";
import { mkdirSync, rmSync, writeFileSync, cpSync, existsSync, readFileSync, readdirSync } from "node:fs";
import { extname, join, resolve } from "node:path";
import { runBuild } from "./cmd-build.js";
import { loadConfig, goEnv } from "./config.js";
function sh(cmd, args) {
    const r = spawnSync(cmd, args, { encoding: "utf8", env: goEnv() });
    if (r.status !== 0) {
        throw new Error(`${cmd} failed:\n${(r.stderr || r.stdout || "").trim()}`);
    }
    return r.stdout ?? "";
}
/** Debian package names allow only a-z, 0-9 and + - . */
export function debianName(name) {
    const clean = name.toLowerCase().replace(/[^a-z0-9+.-]+/g, "-").replace(/^[^a-z0-9]+|-+$/g, "");
    return clean.length >= 2 ? clean : "hfd-app";
}
// Control and .desktop files are line based.
const oneLine = (s) => s.replace(/\s+/g, " ").trim();
function desktopEntry(name, binaryName, comment, icon) {
    return `[Desktop Entry]
Type=Application
Version=1.0
Name=${name}
Comment=${comment}
Exec=/usr/bin/${binaryName}
Icon=${icon}
Terminal=false
Categories=Utility;
`;
}
// The -o target of the configured go build; else the first file in build/bin.
function findBinary(appDir, goBuild) {
    const out = goBuild.match(/\s-o[ =]+(?:"([^"]+)"|'([^']+)'|(\S+))/);
    const target = out?.[1] ?? out?.[2] ?? out?.[3];
    if (target) {
        const path = resolve(appDir, target);
        return existsSync(path) ? path : null;
    }
    const binDir = join(appDir, "build", "bin");
    if (!existsSync(binDir))
        return null;
    const first = readdirSync(binDir).find((f) => !f.endsWith(".test") && !f.endsWith(".log"));
    return first ? join(binDir, first) : null;
}
export async function runPackage(dir) {
    const cfg = loadConfig(dir);
    let json = {};
    try {
        json = JSON.parse(readFileSync(join(cfg.appDir, "hfd.json"), "utf8"));
    }
    catch {
        // defaults fine
    }
    let name = json.package?.name ?? json.app?.name;
    if (!name) {
        // fall back to the Go module name (hfd-code, demo, …)
        const goMod = join(cfg.appDir, "go.mod");
        if (existsSync(goMod)) {
            name = readFileSync(goMod, "utf8").match(/^module\s+(\S+)/m)?.[1]?.split("/").pop();
        }
    }
    const displayName = oneLine(name ?? "hfd-app");
    const pkg = debianName(displayName);
    const version = json.package?.version ?? "0.1.0";
    if (!/^\d[A-Za-z0-9.+~-]*$/.test(version)) {
        throw new Error(`package.version "${version}" is not a valid Debian version`);
    }
    const comment = oneLine(json.package?.description || `${displayName} desktop app built with HFD`);
    const maintainer = oneLine(json.package?.maintainer ?? "");
    if (!maintainer) {
        console.warn('hfd: set package.maintainer ("Name <email>") in hfd.json');
    }
    const iconSource = json.package?.icon ? resolve(cfg.appDir, json.package.icon) : null;
    if (iconSource && (!existsSync(iconSource) || !/\.(png|svg)$/.test(iconSource))) {
        throw new Error(`package.icon must be an existing .png or .svg file: ${iconSource}`);
    }
    console.log(`▸ package app ${cfg.appDir}`);
    await runBuild(dir); // bindings + frontend + go build
    const binary = findBinary(cfg.appDir, cfg.goBuild);
    if (!binary)
        throw new Error("no binary after build (check goBuild's -o path)");
    const pkgRoot = resolve(cfg.appDir, "build", "deb");
    rmSync(pkgRoot, { recursive: true, force: true });
    mkdirSync(join(pkgRoot, "DEBIAN"), { recursive: true });
    mkdirSync(join(pkgRoot, "usr", "bin"), { recursive: true });
    mkdirSync(join(pkgRoot, "usr", "share", "applications"), { recursive: true });
    cpSync(binary, join(pkgRoot, "usr", "bin", pkg));
    let icon = "applications-utilities";
    if (iconSource) {
        icon = pkg;
        mkdirSync(join(pkgRoot, "usr", "share", "pixmaps"), { recursive: true });
        cpSync(iconSource, join(pkgRoot, "usr", "share", "pixmaps", pkg + extname(iconSource)));
    }
    writeFileSync(join(pkgRoot, "usr", "share", "applications", `${pkg}.desktop`), desktopEntry(displayName, pkg, comment, icon));
    // control: architecture from dpkg
    const arch = sh("dpkg", ["--print-architecture"]).trim();
    writeFileSync(join(pkgRoot, "DEBIAN", "control"), `Package: ${pkg}\n` +
        `Version: ${version}\n` +
        `Section: utils\n` +
        `Priority: optional\n` +
        `Architecture: ${arch}\n` +
        `Maintainer: ${maintainer || "Unknown <unknown@localhost>"}\n` +
        `Depends: libgtk-3-0, libwebkit2gtk-4.1-0\n` +
        `Recommends: libnotify-bin\n` +
        `Description: ${comment}\n` +
        ` Built with Hyggshi Framework Desktop (Go + GTK/WebKitGTK).\n`);
    const deb = resolve(cfg.appDir, "build", `${pkg}_${version}_${arch}.deb`);
    sh("dpkg-deb", ["--root-owner-group", "--build", pkgRoot, deb]);
    const info = sh("dpkg-deb", ["--info", deb]);
    console.log(`✓ package built: ${deb}`);
    console.log(info.trim().split("\n").slice(0, 4).join("\n"));
}

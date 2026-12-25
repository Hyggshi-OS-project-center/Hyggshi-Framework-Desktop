import * as monaco from "monaco-editor";
import editorWorker from "monaco-editor/esm/vs/editor/editor.worker?worker";
import jsonWorker from "monaco-editor/esm/vs/language/json/json.worker?worker";
import cssWorker from "monaco-editor/esm/vs/language/css/css.worker?worker";
import htmlWorker from "monaco-editor/esm/vs/language/html/html.worker?worker";
import tsWorker from "monaco-editor/esm/vs/language/typescript/ts.worker?worker";

// Configure web workers for Monaco Editor in Vite
// @ts-ignore
window.MonacoEnvironment = {
  getWorker(_: any, label: string) {
    if (label === "json") {
      return new jsonWorker();
    }
    if (label === "css" || label === "scss" || label === "less") {
      return new cssWorker();
    }
    if (label === "html" || label === "handlebars" || label === "razor") {
      return new htmlWorker();
    }
    if (label === "typescript" || label === "javascript") {
      return new tsWorker();
    }
    return new editorWorker();
  },
};

// Define custom premium dark theme
monaco.editor.defineTheme("hfd-dark", {
  base: "vs-dark",
  inherit: true,
  rules: [
    { token: "comment", foreground: "71717a", fontStyle: "italic" },
    { token: "keyword", foreground: "c084fc", fontStyle: "bold" },
    { token: "string", foreground: "34d399" },
    { token: "number", foreground: "f472b6" },
    { token: "type", foreground: "38bdf8" },
    { token: "function", foreground: "60a5fa" },
    { token: "variable", foreground: "f4f4f5" },
  ],
  colors: {
    "editor.background": "#141416",
    "editor.foreground": "#f4f4f5",
    "editorCursor.foreground": "#c084fc",
    "editor.lineHighlightBackground": "#20202488",
    "editorLineNumber.foreground": "#52525b",
    "editorLineNumber.activeForeground": "#a855f7",
    "editor.selectionBackground": "#9333ea44",
    "editorIndentGuide.background": "#27272a",
    "editorIndentGuide.activeBackground": "#52525b",
    "editorOverviewRuler.border": "#1f1f23",
  },
});

monaco.editor.defineTheme("hfd-light", {
  base: "vs",
  inherit: true,
  rules: [
    { token: "comment", foreground: "9ca3af", fontStyle: "italic" },
    { token: "keyword", foreground: "7c3aed", fontStyle: "bold" },
    { token: "string", foreground: "059669" },
    { token: "number", foreground: "db2777" },
    { token: "type", foreground: "0284c7" },
    { token: "function", foreground: "2563eb" },
  ],
  colors: {
    "editor.background": "#fafafa",
    "editor.foreground": "#18181b",
    "editorCursor.foreground": "#7c3aed",
    "editor.lineHighlightBackground": "#f4f4f5",
    "editorLineNumber.foreground": "#a1a1aa",
    "editorLineNumber.activeForeground": "#7c3aed",
    "editor.selectionBackground": "#c4b5fd55",
    "editorIndentGuide.background": "#e4e4e7",
    "editorIndentGuide.activeBackground": "#a1a1aa",
  },
});

export { monaco };

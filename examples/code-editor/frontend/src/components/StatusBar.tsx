import React from "react";
import { FileTab } from "../types";
import { Terminal } from "lucide-react";

interface StatusBarProps {
  activeTab: FileTab | null;
  cursorPos: { line: number; col: number };
  tabSize: number;
  onLanguageChange: (lang: string) => void;
}

const SUPPORTED_LANGUAGES = [
  "plaintext",
  "typescript",
  "javascript",
  "go",
  "python",
  "rust",
  "html",
  "css",
  "json",
  "markdown",
  "sql",
  "shell",
  "yaml",
  "c",
  "cpp",
  "java",
  "php",
  "ruby",
  "dockerfile",
];

export const StatusBar: React.FC<StatusBarProps> = ({
  activeTab,
  cursorPos,
  tabSize,
  onLanguageChange,
}) => {
  return (
    <footer className="h-6 bg-[#111114] border-t border-[#27272a] px-3 flex items-center justify-between text-[11px] text-zinc-400 select-none">
      {/* Left: Active file info */}
      <div className="flex items-center gap-3 truncate">
        <div className="flex items-center gap-1.5 text-zinc-300 font-mono">
          <Terminal className="w-3 h-3 text-purple-400" />
          <span className="truncate max-w-[280px]">
            {activeTab?.path || (activeTab ? "Untitled" : "Ready")}
          </span>
        </div>

        {activeTab?.isDirty && (
          <span className="text-amber-400 font-medium">Unsaved changes</span>
        )}
      </div>

      {/* Right: Metrics & Language dropdown */}
      <div className="flex items-center gap-3">
        {activeTab && (
          <>
            <div>
              Ln <span className="text-zinc-200">{cursorPos.line}</span>, Col{" "}
              <span className="text-zinc-200">{cursorPos.col}</span>
            </div>

            <div className="h-3 w-[1px] bg-zinc-800" />

            <div>Spaces: {tabSize}</div>

            <div className="h-3 w-[1px] bg-zinc-800" />

            <div>UTF-8</div>

            <div className="h-3 w-[1px] bg-zinc-800" />

            {/* Language selector */}
            <select
              value={activeTab.language}
              onChange={(e) => onLanguageChange(e.target.value)}
              className="bg-transparent text-purple-400 hover:text-purple-300 cursor-pointer font-medium focus:outline-none"
            >
              {SUPPORTED_LANGUAGES.map((lang) => (
                <option key={lang} value={lang} className="bg-[#18181b] text-zinc-200">
                  {lang.toUpperCase()}
                </option>
              ))}
            </select>
          </>
        )}

        <div className="h-3 w-[1px] bg-zinc-800" />

        <div className="flex items-center gap-1 text-[10px] text-zinc-400 bg-purple-950/40 border border-purple-800/40 px-1.5 py-0.5 rounded">
          <span>HFD 0.2</span>
        </div>
      </div>
    </footer>
  );
};

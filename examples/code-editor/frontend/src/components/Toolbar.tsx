import React from "react";
import {
  FilePlus,
  FolderOpen,
  Save,
  Wand2,
  PanelLeft,
  Map,
  WrapText,
  Sun,
  Moon,
  BarChart2,
  Folder,
} from "lucide-react";
import { EditorSettings } from "../types";

interface ToolbarProps {
  settings: EditorSettings;
  sidebarOpen: boolean;
  canSave: boolean;
  onNew: () => void;
  onOpen: () => void;
  onOpenFolder: () => void;
  onSave: () => void;
  onFormat: () => void;
  onToggleSidebar: () => void;
  onToggleMinimap: () => void;
  onToggleWordWrap: () => void;
  onToggleTheme: () => void;
  onShowStats: () => void;
}

export const Toolbar: React.FC<ToolbarProps> = ({
  settings,
  sidebarOpen,
  canSave,
  onNew,
  onOpen,
  onOpenFolder,
  onSave,
  onFormat,
  onToggleSidebar,
  onToggleMinimap,
  onToggleWordWrap,
  onToggleTheme,
  onShowStats,
}) => {
  return (
    <header className="h-10 bg-[#16161a] border-b border-[#27272a] px-3 flex items-center justify-between select-none text-zinc-300">
      {/* Left: App title and quick actions */}
      <div className="flex items-center gap-2">
        <button
          onClick={onToggleSidebar}
          title={sidebarOpen ? "Hide Explorer" : "Show Explorer"}
          className={`p-1.5 rounded transition-colors ${
            sidebarOpen ? "bg-zinc-800 text-purple-400" : "text-zinc-400 hover:bg-zinc-800 hover:text-white"
          }`}
        >
          <PanelLeft className="w-4 h-4" />
        </button>

        <div className="h-4 w-[1px] bg-zinc-800 mx-1" />

        <div className="flex items-center gap-1">
          <button
            onClick={onNew}
            title="New File (Ctrl+N)"
            className="flex items-center gap-1 px-2 py-1 text-xs rounded hover:bg-zinc-800 text-zinc-300 hover:text-white transition-colors"
          >
            <FilePlus className="w-3.5 h-3.5 text-zinc-400" />
            <span className="hidden sm:inline">New</span>
          </button>

          <button
            onClick={onOpen}
            title="Open File (Ctrl+O)"
            className="flex items-center gap-1 px-2 py-1 text-xs rounded hover:bg-zinc-800 text-zinc-300 hover:text-white transition-colors"
          >
            <Folder className="w-3.5 h-3.5 text-zinc-400" />
            <span className="hidden sm:inline">Open</span>
          </button>

          <button
            onClick={onOpenFolder}
            title="Open Folder"
            className="flex items-center gap-1 px-2 py-1 text-xs rounded hover:bg-zinc-800 text-zinc-300 hover:text-white transition-colors"
          >
            <FolderOpen className="w-3.5 h-3.5 text-zinc-400" />
            <span className="hidden sm:inline">Folder</span>
          </button>

          <button
            onClick={onSave}
            disabled={!canSave}
            title="Save File (Ctrl+S)"
            className={`flex items-center gap-1 px-2.5 py-1 text-xs rounded font-medium transition-colors ${
              canSave
                ? "bg-purple-600 hover:bg-purple-500 text-white shadow-sm"
                : "text-zinc-500 hover:bg-zinc-800/40 cursor-not-allowed"
            }`}
          >
            <Save className="w-3.5 h-3.5" />
            <span>Save</span>
          </button>
        </div>
      </div>

      {/* Center: Branding */}
      <div className="hidden md:flex items-center gap-1.5 text-xs text-zinc-400">
        <span className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse" />
        <span className="font-semibold text-zinc-200">HFD</span>
        <span className="text-zinc-600">/</span>
        <span className="text-zinc-300">Monaco Editor</span>
      </div>

      {/* Right: View toggles & Stats */}
      <div className="flex items-center gap-1">
        <button
          onClick={onFormat}
          title="Format Document (Shift+Alt+F)"
          className="p-1.5 text-zinc-400 hover:text-white hover:bg-zinc-800 rounded transition-colors"
        >
          <Wand2 className="w-4 h-4" />
        </button>

        <button
          onClick={onToggleWordWrap}
          title={`Word Wrap: ${settings.wordWrap.toUpperCase()}`}
          className={`p-1.5 rounded transition-colors ${
            settings.wordWrap === "on"
              ? "bg-zinc-800 text-purple-400"
              : "text-zinc-400 hover:text-white hover:bg-zinc-800"
          }`}
        >
          <WrapText className="w-4 h-4" />
        </button>

        <button
          onClick={onToggleMinimap}
          title={`Minimap: ${settings.minimap ? "ON" : "OFF"}`}
          className={`p-1.5 rounded transition-colors ${
            settings.minimap
              ? "bg-zinc-800 text-purple-400"
              : "text-zinc-400 hover:text-white hover:bg-zinc-800"
          }`}
        >
          <Map className="w-4 h-4" />
        </button>

        <button
          onClick={onShowStats}
          title="Document Statistics"
          className="p-1.5 text-zinc-400 hover:text-white hover:bg-zinc-800 rounded transition-colors"
        >
          <BarChart2 className="w-4 h-4" />
        </button>

        <button
          onClick={onToggleTheme}
          title={`Theme: ${settings.theme === "hfd-dark" ? "Dark" : "Light"}`}
          className="p-1.5 text-zinc-400 hover:text-white hover:bg-zinc-800 rounded transition-colors"
        >
          {settings.theme === "hfd-dark" ? (
            <Sun className="w-4 h-4 text-amber-400" />
          ) : (
            <Moon className="w-4 h-4 text-indigo-400" />
          )}
        </button>
      </div>
    </header>
  );
};

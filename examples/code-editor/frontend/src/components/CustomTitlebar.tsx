import React, { useState, useEffect, useRef } from "react";
import { Minus, Square, Copy, X, Code2 } from "lucide-react";
import { api } from "../hfd-api";

interface CustomTitlebarProps {
  title: string;
  isDirty?: boolean;
  onNew?: () => void;
  onOpen?: () => void;
  onOpenFolder?: () => void;
  onSave?: () => void;
  onToggleSidebar?: () => void;
  onToggleMinimap?: () => void;
  onToggleTheme?: () => void;
  onAbout?: () => void;
}

export const CustomTitlebar: React.FC<CustomTitlebarProps> = ({
  title,
  isDirty,
  onNew,
  onOpen,
  onOpenFolder,
  onSave,
  onToggleSidebar,
  onToggleMinimap,
  onToggleTheme,
  onAbout,
}) => {
  const [isMaximized, setIsMaximized] = useState(false);
  const [openMenu, setOpenMenu] = useState<string | null>(null);
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    api
      .windowIsMaximized()
      .then((res) => {
        if (res) setIsMaximized(res.maximized);
      })
      .catch(() => {});
  }, []);

  // Close menus when clicking outside
  useEffect(() => {
    const handleClickOutside = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setOpenMenu(null);
      }
    };
    window.addEventListener("mousedown", handleClickOutside);
    return () => window.removeEventListener("mousedown", handleClickOutside);
  }, []);

  const handleMinimize = (e: React.MouseEvent) => {
    e.stopPropagation();
    api.windowMinimize().catch(console.error);
  };

  const handleToggleMaximize = (e?: React.MouseEvent) => {
    if (e) e.stopPropagation();
    api
      .windowToggleMaximize()
      .then((res) => {
        if (res) setIsMaximized(res.maximized);
      })
      .catch(console.error);
  };

  const handleClose = (e: React.MouseEvent) => {
    e.stopPropagation();
    api.windowClose().catch(console.error);
  };

  const handleMouseDown = (e: React.MouseEvent) => {
    const target = e.target as HTMLElement;
    // Crucial: do not trigger native window drag if user clicked on button or interactive elements
    if (target.closest("button") || target.closest("[data-no-drag]")) {
      return;
    }
    if (e.button === 0) {
      api.windowStartDrag().catch(console.error);
    }
  };

  return (
    <header
      onMouseDown={handleMouseDown}
      onDoubleClick={handleToggleMaximize}
      className="h-[34px] bg-[#121215] border-b border-[#27272a] flex items-center justify-between select-none px-2 text-xs text-zinc-300 relative cursor-default shrink-0 z-40"
      style={
        {
          WebkitAppRegion: "drag",
          WebkitUserSelect: "none",
          userSelect: "none",
        } as any
      }
    >
      {/* Left: App Logo & VS Code style App Menus */}
      <div
        ref={menuRef}
        data-no-drag
        onMouseDown={(e) => e.stopPropagation()}
        className="flex items-center gap-1 z-30 select-none relative"
        style={{ WebkitAppRegion: "no-drag", WebkitUserSelect: "none", userSelect: "none" } as any}
      >
        <div className="flex items-center gap-1.5 pr-2 select-none">
          <div className="w-5 h-5 rounded-md bg-gradient-to-tr from-purple-600 to-indigo-500 flex items-center justify-center text-white shadow-xs pointer-events-none select-none">
            <Code2 className="w-3.5 h-3.5 pointer-events-none select-none" />
          </div>
          <span className="font-semibold text-zinc-200 tracking-tight text-[11px] pointer-events-none select-none">
            HFD
          </span>
        </div>

        {/* Menu Items: File, Edit, View, Help */}
        <div className="flex items-center text-[11px] select-none text-zinc-400">
          <div className="relative" style={{ position: "relative" }}>
            <button
              onClick={() => setOpenMenu(openMenu === "file" ? null : "file")}
              className={`px-2 py-1 rounded hover:bg-zinc-800/80 hover:text-white transition-colors cursor-pointer select-none ${
                openMenu === "file" ? "bg-zinc-800 text-white" : ""
              }`}
            >
              File
            </button>
            {openMenu === "file" && (
              <div
                style={{
                  position: "absolute",
                  left: 0,
                  top: "100%",
                  marginTop: "4px",
                  width: "180px",
                  backgroundColor: "#18181c",
                  border: "1px solid #27272a",
                  borderRadius: "8px",
                  boxShadow: "0 12px 28px rgba(0,0,0,0.75)",
                  padding: "4px 0",
                  zIndex: 9999,
                }}
                className="py-1 text-xs"
              >
                <button
                  onClick={() => { onNew?.(); setOpenMenu(null); }}
                  className="w-full text-left px-3 py-1.5 hover:bg-purple-600 hover:text-white flex justify-between items-center text-zinc-200 cursor-pointer"
                >
                  <span>New File</span>
                  <span className="text-[10px] opacity-60">Ctrl+N</span>
                </button>
                <button
                  onClick={() => { onOpen?.(); setOpenMenu(null); }}
                  className="w-full text-left px-3 py-1.5 hover:bg-purple-600 hover:text-white flex justify-between items-center text-zinc-200 cursor-pointer"
                >
                  <span>Open File…</span>
                  <span className="text-[10px] opacity-60">Ctrl+O</span>
                </button>
                <button
                  onClick={() => { onOpenFolder?.(); setOpenMenu(null); }}
                  className="w-full text-left px-3 py-1.5 hover:bg-purple-600 hover:text-white text-zinc-200 cursor-pointer"
                >
                  Open Folder…
                </button>
                <div className="h-[1px] bg-zinc-800 my-1" />
                <button
                  onClick={() => { onSave?.(); setOpenMenu(null); }}
                  className="w-full text-left px-3 py-1.5 hover:bg-purple-600 hover:text-white flex justify-between items-center text-zinc-200 cursor-pointer"
                >
                  <span>Save</span>
                  <span className="text-[10px] opacity-60">Ctrl+S</span>
                </button>
                <div className="h-[1px] bg-zinc-800 my-1" />
                <button
                  onClick={(e) => { handleClose(e); setOpenMenu(null); }}
                  className="w-full text-left px-3 py-1.5 hover:bg-rose-600 hover:text-white text-zinc-200 cursor-pointer"
                >
                  Exit
                </button>
              </div>
            )}
          </div>

          <div className="relative" style={{ position: "relative" }}>
            <button
              onClick={() => setOpenMenu(openMenu === "view" ? null : "view")}
              className={`px-2 py-1 rounded hover:bg-zinc-800/80 hover:text-white transition-colors cursor-pointer select-none ${
                openMenu === "view" ? "bg-zinc-800 text-white" : ""
              }`}
            >
              View
            </button>
            {openMenu === "view" && (
              <div
                style={{
                  position: "absolute",
                  left: 0,
                  top: "100%",
                  marginTop: "4px",
                  width: "180px",
                  backgroundColor: "#18181c",
                  border: "1px solid #27272a",
                  borderRadius: "8px",
                  boxShadow: "0 12px 28px rgba(0,0,0,0.75)",
                  padding: "4px 0",
                  zIndex: 9999,
                }}
                className="py-1 text-xs"
              >
                <button
                  onClick={() => { onToggleSidebar?.(); setOpenMenu(null); }}
                  className="w-full text-left px-3 py-1.5 hover:bg-purple-600 hover:text-white flex justify-between items-center text-zinc-200 cursor-pointer"
                >
                  <span>Toggle Explorer</span>
                  <span className="text-[10px] opacity-60">Ctrl+B</span>
                </button>
                <button
                  onClick={() => { onToggleMinimap?.(); setOpenMenu(null); }}
                  className="w-full text-left px-3 py-1.5 hover:bg-purple-600 hover:text-white text-zinc-200 cursor-pointer"
                >
                  Toggle Minimap
                </button>
                <button
                  onClick={() => { onToggleTheme?.(); setOpenMenu(null); }}
                  className="w-full text-left px-3 py-1.5 hover:bg-purple-600 hover:text-white text-zinc-200 cursor-pointer"
                >
                  Toggle Theme
                </button>
              </div>
            )}
          </div>

          <div className="relative">
            <button
              onClick={() => { onAbout?.(); setOpenMenu(null); }}
              className="px-2 py-1 rounded hover:bg-zinc-800/80 hover:text-white transition-colors cursor-pointer select-none"
            >
              Help
            </button>
          </div>
        </div>
      </div>

      {/* Center: Draggable Document Title (Unselectable) */}
      <div className="flex-1 flex items-center justify-center mx-4 truncate pointer-events-none select-none">
        <div
          className="flex items-center gap-1.5 text-zinc-300 font-mono text-[11px] bg-[#18181c] px-3 py-1 rounded-md border border-zinc-800/80 shadow-xs max-w-sm truncate select-none pointer-events-none"
          style={{ WebkitUserSelect: "none", userSelect: "none" } as any}
        >
          <span
            className="truncate select-none pointer-events-none text-zinc-200 font-medium"
            style={{ WebkitUserSelect: "none", userSelect: "none" } as any}
          >
            {title}
          </span>
          {isDirty && (
            <span className="w-1.5 h-1.5 rounded-full bg-purple-400 shrink-0 select-none pointer-events-none" />
          )}
        </div>
      </div>

      {/* Right: Window Controls */}
      <div
        data-no-drag
        onMouseDown={(e) => e.stopPropagation()}
        onDoubleClick={(e) => e.stopPropagation()}
        className="flex items-center h-full -mr-2 z-30 select-none"
        style={{ WebkitAppRegion: "no-drag", WebkitUserSelect: "none", userSelect: "none" } as any}
      >
        <button
          type="button"
          onMouseDown={(e) => e.stopPropagation()}
          onClick={handleMinimize}
          title="Minimize"
          className="h-full px-3.5 text-zinc-400 hover:text-white hover:bg-zinc-800/90 flex items-center justify-center transition-colors cursor-pointer select-none"
        >
          <Minus className="w-3.5 h-3.5 pointer-events-none select-none" />
        </button>

        <button
          type="button"
          onMouseDown={(e) => e.stopPropagation()}
          onClick={handleToggleMaximize}
          title={isMaximized ? "Restore" : "Maximize"}
          className="h-full px-3.5 text-zinc-400 hover:text-white hover:bg-zinc-800/90 flex items-center justify-center transition-colors cursor-pointer select-none"
        >
          {isMaximized ? (
            <Copy className="w-3 h-3 rotate-180 pointer-events-none select-none" />
          ) : (
            <Square className="w-3 h-3 pointer-events-none select-none" />
          )}
        </button>

        <button
          type="button"
          onMouseDown={(e) => e.stopPropagation()}
          onClick={handleClose}
          title="Close"
          className="h-full px-4 text-zinc-400 hover:text-white hover:bg-[#e11d48] flex items-center justify-center transition-colors cursor-pointer select-none"
        >
          <X className="w-3.5 h-3.5 pointer-events-none select-none" />
        </button>
      </div>
    </header>
  );
};

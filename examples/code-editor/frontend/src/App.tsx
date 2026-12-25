import React, { useState, useEffect, useCallback, useMemo } from "react";
import { api } from "./hfd-api";
import { FileTab, FileNode, EditorSettings, EditorStats } from "./types";
import { Toolbar } from "./components/Toolbar";
import { TabBar } from "./components/TabBar";
import { FileTree } from "./components/FileTree";
import { EditorView } from "./components/EditorView";
import { StatusBar } from "./components/StatusBar";
import { StatsModal } from "./components/StatsModal";
import { CustomTitlebar } from "./components/CustomTitlebar";

const INITIAL_CODE = `// Welcome to HFD Code Editor!
// Built on Hyggshi Framework Desktop (Go + GTK3 + WebKitGTK)

package main

import (
	"fmt"
	"github.com/hyggshi/hfd"
)

type App struct{}

func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s from HFD Code Editor!", name)
}

func main() {
	fmt.Println("🚀 HFD desktop app running with Monaco Editor!")
}
`;

export const App: React.FC = () => {
  const [tabs, setTabs] = useState<FileTab[]>([
    {
      id: "welcome",
      name: "welcome.go",
      content: INITIAL_CODE,
      language: "go",
      isDirty: false,
      isUntitled: true,
    },
  ]);
  const [activeTabId, setActiveTabId] = useState<string>("welcome");
  const [fileTreeRoot, setFileTreeRoot] = useState<FileNode | null>(null);
  const [sidebarOpen, setSidebarOpen] = useState<boolean>(true);
  const [cursorPos, setCursorPos] = useState({ line: 1, col: 1 });
  const [statsModalOpen, setStatsModalOpen] = useState(false);
  const [statsData, setStatsData] = useState<EditorStats | null>(null);

  const [settings, setSettings] = useState<EditorSettings>({
    theme: "hfd-dark",
    fontSize: 14,
    minimap: true,
    wordWrap: "on",
    tabSize: 4,
  });

  const activeTab = useMemo(
    () => tabs.find((t) => t.id === activeTabId) || null,
    [tabs, activeTabId]
  );

  // Load current workspace directory on startup
  const loadWorkspace = useCallback(async (dirPath: string = ".") => {
    try {
      const res = await api.readDir(dirPath, 3);
      if (res && res.root) {
        setFileTreeRoot(res.root);
      }
    } catch (err) {
      console.warn("Failed to load workspace dir:", err);
    }
  }, []);

  useEffect(() => {
    loadWorkspace(".");
  }, [loadWorkspace]);

  // Update native window title when active tab changes
  useEffect(() => {
    if (activeTab) {
      const dirtyMark = activeTab.isDirty ? " •" : "";
      const title = `${activeTab.name}${dirtyMark} - HFD Code Editor`;
      api.setTitle(title).catch(() => {});
    } else {
      api.setTitle("HFD Code Editor").catch(() => {});
    }
  }, [activeTab?.name, activeTab?.isDirty]);

  // Actions
  const handleNewFile = useCallback(() => {
    const newId = `untitled-${Date.now()}`;
    const newTab: FileTab = {
      id: newId,
      name: `untitled-${tabs.length + 1}.ts`,
      content: "// New TypeScript file\n\n",
      language: "typescript",
      isDirty: false,
      isUntitled: true,
    };
    setTabs((prev) => [...prev, newTab]);
    setActiveTabId(newId);
  }, [tabs.length]);

  const handleOpenFile = useCallback(async () => {
    try {
      const res = await api.openFile();
      if (res.canceled || !res.path) return;

      // Check if already open
      const existing = tabs.find((t) => t.path === res.path);
      if (existing) {
        setActiveTabId(existing.id);
        return;
      }

      const newTab: FileTab = {
        id: res.path,
        name: res.name,
        path: res.path,
        content: res.content,
        language: res.language,
        isDirty: false,
      };
      setTabs((prev) => [...prev, newTab]);
      setActiveTabId(newTab.id);
    } catch (err: any) {
      alert(`Could not open file: ${err.message || err}`);
    }
  }, [tabs]);

  const handleOpenFolder = useCallback(async () => {
    try {
      const res = await api.pickFolder("Select Workspace Folder");
      if (res.canceled || !res.path) return;
      loadWorkspace(res.path);
    } catch (err: any) {
      alert(`Could not open folder: ${err.message || err}`);
    }
  }, [loadWorkspace]);

  const handleSelectFileFromTree = useCallback(
    async (filePath: string) => {
      // Check if tab is already open
      const existing = tabs.find((t) => t.path === filePath);
      if (existing) {
        setActiveTabId(existing.id);
        return;
      }

      try {
        const res = await api.readFile(filePath);
        const newTab: FileTab = {
          id: res.path,
          name: res.name,
          path: res.path,
          content: res.content,
          language: res.language,
          isDirty: false,
        };
        setTabs((prev) => [...prev, newTab]);
        setActiveTabId(newTab.id);
      } catch (err: any) {
        alert(`Failed to read file: ${err.message || err}`);
      }
    },
    [tabs]
  );

  const handleSaveFile = useCallback(async () => {
    if (!activeTab) return;
    try {
      const res = await api.saveFile(activeTab.path || "", activeTab.content);
      if (res.canceled) return;

      const savedPath = res.path;
      const savedName = savedPath.split("/").pop() || activeTab.name;

      setTabs((prev) =>
        prev.map((t) =>
          t.id === activeTab.id
            ? {
                ...t,
                id: savedPath,
                name: savedName,
                path: savedPath,
                isDirty: false,
                isUntitled: false,
              }
            : t
        )
      );
      setActiveTabId(savedPath);

      api.notify("File Saved", `${savedName} saved successfully (${res.bytes} bytes)`);
    } catch (err: any) {
      alert(`Failed to save file: ${err.message || err}`);
    }
  }, [activeTab]);

  const handleCloseTab = useCallback(
    (id: string, e?: React.MouseEvent) => {
      if (e) e.stopPropagation();
      const tabToClose = tabs.find((t) => t.id === id);
      if (tabToClose?.isDirty) {
        const confirmClose = window.confirm(
          `"${tabToClose.name}" has unsaved changes. Close anyway?`
        );
        if (!confirmClose) return;
      }

      const nextTabs = tabs.filter((t) => t.id !== id);
      setTabs(nextTabs);

      if (activeTabId === id) {
        if (nextTabs.length > 0) {
          setActiveTabId(nextTabs[nextTabs.length - 1].id);
        } else {
          setActiveTabId("");
        }
      }
    },
    [tabs, activeTabId]
  );

  const handleContentChange = useCallback((id: string, content: string) => {
    setTabs((prev) =>
      prev.map((t) => (t.id === id ? { ...t, content, isDirty: true } : t))
    );
  }, []);

  const handleLanguageChange = useCallback(
    (language: string) => {
      if (!activeTab) return;
      setTabs((prev) =>
        prev.map((t) => (t.id === activeTab.id ? { ...t, language } : t))
      );
    },
    [activeTab]
  );

  const handleFormat = useCallback(() => {
    // Monaco editor format document action
    const formatBtn = document.querySelector(
      '.monaco-editor [aria-label="Format Document"]'
    ) as HTMLElement;
    if (formatBtn) formatBtn.click();
  }, []);

  const handleToggleSidebar = () => setSidebarOpen((v) => !v);
  const handleToggleMinimap = () =>
    setSettings((s) => ({ ...s, minimap: !s.minimap }));
  const handleToggleWordWrap = () =>
    setSettings((s) => ({
      ...s,
      wordWrap: s.wordWrap === "on" ? "off" : "on",
    }));
  const handleToggleTheme = () =>
    setSettings((s) => ({
      ...s,
      theme: s.theme === "hfd-dark" ? "hfd-light" : "hfd-dark",
    }));

  const handleShowStats = async () => {
    if (!activeTab) return;
    try {
      const stats = await api.getStats(activeTab.content);
      setStatsData(stats);
      setStatsModalOpen(true);
    } catch (err) {
      console.error(err);
    }
  };

  // Listen to native GTK menu bar events
  useEffect(() => {
    if (typeof window !== "undefined" && window.hfd?.on) {
      const unsub = window.hfd.on("menu", ({ action }: { action: string }) => {
        switch (action) {
          case "new-file":
            handleNewFile();
            break;
          case "open-file":
            handleOpenFile();
            break;
          case "open-folder":
            handleOpenFolder();
            break;
          case "save-file":
            handleSaveFile();
            break;
          case "format":
            handleFormat();
            break;
          case "toggle-sidebar":
            handleToggleSidebar();
            break;
          case "toggle-minimap":
            handleToggleMinimap();
            break;
          case "toggle-theme":
            handleToggleTheme();
            break;
          case "about":
            alert(
              "HFD Code Editor v0.2.0\nPowered by Hyggshi Framework Desktop & Monaco Editor\nPure Go runtime + GTK3/WebKitGTK"
            );
            break;
        }
      });
      return unsub;
    }
  }, [
    handleNewFile,
    handleOpenFile,
    handleOpenFolder,
    handleSaveFile,
    handleFormat,
  ]);

  // Global keyboard shortcuts (Ctrl+S, Ctrl+O, Ctrl+N, Ctrl+W, Ctrl+B)
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key === "s") {
        e.preventDefault();
        handleSaveFile();
      } else if ((e.ctrlKey || e.metaKey) && e.key === "o") {
        e.preventDefault();
        handleOpenFile();
      } else if ((e.ctrlKey || e.metaKey) && e.key === "n") {
        e.preventDefault();
        handleNewFile();
      } else if ((e.ctrlKey || e.metaKey) && e.key === "w") {
        e.preventDefault();
        if (activeTabId) handleCloseTab(activeTabId);
      } else if ((e.ctrlKey || e.metaKey) && e.key === "b") {
        e.preventDefault();
        handleToggleSidebar();
      }
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [handleSaveFile, handleOpenFile, handleNewFile, handleCloseTab, activeTabId]);

  return (
    <div
      className={`h-screen w-screen flex flex-col overflow-hidden font-sans ${
        settings.theme === "hfd-dark" ? "dark bg-[#141416]" : "bg-white"
      }`}
    >
      {/* Native-like Custom Titlebar with dragging & window controls */}
      <CustomTitlebar
        title={activeTab ? activeTab.name : "HFD Code Editor"}
        isDirty={activeTab?.isDirty}
        onNew={handleNewFile}
        onOpen={handleOpenFile}
        onOpenFolder={handleOpenFolder}
        onSave={handleSaveFile}
        onToggleSidebar={handleToggleSidebar}
        onToggleMinimap={handleToggleMinimap}
        onToggleTheme={handleToggleTheme}
        onAbout={() =>
          alert(
            "HFD Code Editor v0.2.0\nBuilt on Hyggshi Framework Desktop & Monaco Editor\nPure Go runtime + WebKitGTK"
          )
        }
      />

      {/* Top Toolbar */}
      <Toolbar
        settings={settings}
        sidebarOpen={sidebarOpen}
        canSave={!!activeTab?.isDirty}
        onNew={handleNewFile}
        onOpen={handleOpenFile}
        onOpenFolder={handleOpenFolder}
        onSave={handleSaveFile}
        onFormat={handleFormat}
        onToggleSidebar={handleToggleSidebar}
        onToggleMinimap={handleToggleMinimap}
        onToggleWordWrap={handleToggleWordWrap}
        onToggleTheme={handleToggleTheme}
        onShowStats={handleShowStats}
      />

      {/* Main Workspace Area */}
      <div className="flex-1 flex overflow-hidden">
        {/* Left Sidebar / File Explorer */}
        {sidebarOpen && (
          <aside className="w-64 shrink-0 h-full overflow-hidden">
            <FileTree
              root={fileTreeRoot}
              activePath={activeTab?.path}
              onSelectFile={handleSelectFileFromTree}
              onOpenFolder={handleOpenFolder}
              onRefresh={() => loadWorkspace(fileTreeRoot?.path || ".")}
              onNewFile={handleNewFile}
            />
          </aside>
        )}

        {/* Center: Tabs + Monaco Editor */}
        <main className="flex-1 flex flex-col h-full overflow-hidden bg-[#141416]">
          <TabBar
            tabs={tabs}
            activeId={activeTabId}
            onSelectTab={setActiveTabId}
            onCloseTab={handleCloseTab}
            onNewTab={handleNewFile}
          />

          <div className="flex-1 h-full overflow-hidden">
            <EditorView
              activeTab={activeTab}
              settings={settings}
              onChangeContent={handleContentChange}
              onCursorChange={(line, col) => setCursorPos({ line, col })}
              onSave={handleSaveFile}
              onOpen={handleOpenFile}
              onNew={handleNewFile}
            />
          </div>
        </main>
      </div>

      {/* Bottom Status Bar */}
      <StatusBar
        activeTab={activeTab}
        cursorPos={cursorPos}
        tabSize={settings.tabSize}
        onLanguageChange={handleLanguageChange}
      />

      {/* Statistics Modal */}
      {statsModalOpen && (
        <StatsModal
          filename={activeTab?.name || "untitled"}
          stats={statsData}
          onClose={() => setStatsModalOpen(false)}
        />
      )}
    </div>
  );
};

export default App;

import React, { useEffect, useRef } from "react";
import { monaco } from "../monaco-setup";
import { FileTab, EditorSettings } from "../types";

interface EditorViewProps {
  activeTab: FileTab | null;
  settings: EditorSettings;
  onChangeContent: (id: string, content: string) => void;
  onCursorChange: (line: number, col: number) => void;
  onSave: () => void;
  onOpen: () => void;
  onNew: () => void;
}

export const EditorView: React.FC<EditorViewProps> = ({
  activeTab,
  settings,
  onChangeContent,
  onCursorChange,
  onSave,
  onOpen,
  onNew,
}) => {
  const containerRef = useRef<HTMLDivElement>(null);
  const editorRef = useRef<monaco.editor.IStandaloneCodeEditor | null>(null);
  const modelsRef = useRef<Map<string, monaco.editor.ITextModel>>(new Map());

  // Initialize Monaco Editor instance
  useEffect(() => {
    if (!containerRef.current) return;

    const editor = monaco.editor.create(containerRef.current, {
      theme: settings.theme,
      fontSize: settings.fontSize,
      fontFamily: "'JetBrains Mono', 'Fira Code', 'Consolas', monospace",
      fontLigatures: true,
      minimap: { enabled: settings.minimap },
      wordWrap: settings.wordWrap,
      tabSize: settings.tabSize,
      automaticLayout: true,
      scrollBeyondLastLine: false,
      renderLineHighlight: "all",
      lineNumbers: "on",
      bracketPairColorization: { enabled: true },
      cursorBlinking: "smooth",
      cursorSmoothCaretAnimation: "on",
      smoothScrolling: true,
      padding: { top: 12, bottom: 12 },
    });

    editorRef.current = editor;

    // Track cursor movements
    const cursorSub = editor.onDidChangeCursorPosition((e) => {
      onCursorChange(e.position.lineNumber, e.position.column);
    });

    // Custom Keybindings
    editor.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.KeyS, () => {
      onSave();
    });
    editor.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.KeyO, () => {
      onOpen();
    });
    editor.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.KeyN, () => {
      onNew();
    });

    const resizeObserver = new ResizeObserver(() => {
      editor.layout();
    });
    resizeObserver.observe(containerRef.current);

    return () => {
      cursorSub.dispose();
      resizeObserver.disconnect();
      editor.dispose();
      modelsRef.current.forEach((m) => m.dispose());
      modelsRef.current.clear();
    };
  }, []);

  // Update theme & settings dynamically
  useEffect(() => {
    if (!editorRef.current) return;
    monaco.editor.setTheme(settings.theme);
    editorRef.current.updateOptions({
      fontSize: settings.fontSize,
      minimap: { enabled: settings.minimap },
      wordWrap: settings.wordWrap,
      tabSize: settings.tabSize,
    });
  }, [settings]);

  // Switch or create model when activeTab changes
  useEffect(() => {
    const editor = editorRef.current;
    if (!editor || !activeTab) return;

    let model = modelsRef.current.get(activeTab.id);
    if (!model || model.isDisposed()) {
      // Determine URI and language
      const ext = activeTab.name.includes(".") ? activeTab.name.split(".").pop() : "txt";
      const uri = monaco.Uri.parse(`inmemory://hfd/${activeTab.id}/${activeTab.name}`);
      
      model = monaco.editor.createModel(activeTab.content, activeTab.language, uri);
      modelsRef.current.set(activeTab.id, model);

      model.onDidChangeContent(() => {
        if (!model) return;
        const value = model.getValue();
        onChangeContent(activeTab.id, value);
      });
    } else {
      // Synchronize language if changed
      const currentLang = model.getLanguageId();
      if (currentLang !== activeTab.language) {
        monaco.editor.setModelLanguage(model, activeTab.language);
      }
    }

    if (editor.getModel() !== model) {
      editor.setModel(model);
      editor.focus();
    }
  }, [activeTab?.id, activeTab?.language]);

  if (!activeTab) {
    return (
      <div className="h-full w-full flex flex-col items-center justify-center bg-[#141416] text-zinc-400 select-none">
        <div className="max-w-md text-center p-6 space-y-4">
          <div className="w-16 h-16 mx-auto rounded-2xl bg-purple-500/10 border border-purple-500/20 flex items-center justify-center text-purple-400 font-bold text-xl shadow-lg">
            HFD
          </div>
          <div>
            <h2 className="text-lg font-semibold text-zinc-200">HFD Code Editor</h2>
            <p className="text-xs text-zinc-400 mt-1">
              Ultra-lightweight native desktop editor powered by WebKitGTK and Monaco.
            </p>
          </div>
          <div className="grid grid-cols-2 gap-2 text-xs pt-2">
            <button
              onClick={onNew}
              className="p-2.5 bg-zinc-800 hover:bg-zinc-700 text-zinc-200 rounded-lg text-left transition-colors flex items-center justify-between"
            >
              <span>New File</span>
              <kbd className="px-1.5 py-0.5 bg-zinc-900 border border-zinc-700 rounded text-[10px]">Ctrl+N</kbd>
            </button>
            <button
              onClick={onOpen}
              className="p-2.5 bg-zinc-800 hover:bg-zinc-700 text-zinc-200 rounded-lg text-left transition-colors flex items-center justify-between"
            >
              <span>Open File</span>
              <kbd className="px-1.5 py-0.5 bg-zinc-900 border border-zinc-700 rounded text-[10px]">Ctrl+O</kbd>
            </button>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="relative h-full w-full overflow-hidden bg-[#141416]">
      <div ref={containerRef} className="h-full w-full" />
    </div>
  );
};

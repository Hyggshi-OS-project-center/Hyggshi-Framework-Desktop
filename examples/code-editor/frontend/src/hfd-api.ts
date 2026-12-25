import { FileNode, EditorStats } from "./types";

declare global {
  interface Window {
    hfd?: {
      call: (name: string, args?: any) => Promise<any>;
      on: (event: string, cb: (payload: any) => void) => () => void;
      off: (event: string, cb: (payload: any) => void) => void;
      _emit?: (event: string, payload: any) => void;
    };
  }
}

async function hfdCall<T = any>(name: string, args: any = {}): Promise<T> {
  if (typeof window !== "undefined" && window.hfd?.call) {
    return window.hfd.call(name, args);
  }
  console.warn(`[HFD API] Mock call: ${name}`, args);
  // Fallbacks for browser testing without HFD native runtime
  if (name === "Stats") {
    const text = args.content || "";
    const lines = text.split("\n").length;
    const words = text.trim() ? text.trim().split(/\s+/).length : 0;
    return {
      lines,
      words,
      characters: text.length,
      bytes: new TextEncoder().encode(text).length,
    } as any;
  }
  throw new Error(`HFD runtime not available for ${name}`);
}

export const api = {
  pickFile: (title?: string) =>
    hfdCall<{ path: string; canceled: boolean }>("PickFile", { title }),

  pickFolder: (title?: string) =>
    hfdCall<{ path: string; canceled: boolean }>("PickFolder", { title }),

  openFile: (path?: string) =>
    hfdCall<{
      path: string;
      name: string;
      content: string;
      language: string;
      size: number;
      canceled: boolean;
    }>("OpenFile", { path: path || "" }),

  saveFile: (path: string, content: string) =>
    hfdCall<{ path: string; bytes: number; canceled: boolean }>("SaveFile", {
      path,
      content,
    }),

  readDir: (path: string, maxDepth: number = 3) =>
    hfdCall<{ root: FileNode }>("ReadDir", { path, maxDepth }),

  readFile: (path: string) =>
    hfdCall<{
      path: string;
      name: string;
      content: string;
      language: string;
      size: number;
    }>("ReadFile", { path }),

  writeFile: (path: string, content: string) =>
    hfdCall<{ success: boolean; size: number }>("WriteFile", { path, content }),

  setTitle: (title: string) =>
    hfdCall<{ success: boolean }>("SetTitle", { title }),

  notify: (title: string, body: string) =>
    hfdCall<{ sent: boolean }>("Notify", { title, body }),

  clipboardSet: (text: string) =>
    hfdCall<{ success: boolean }>("ClipboardSet", { text }),

  clipboardGet: () =>
    hfdCall<{ text: string; success: boolean }>("ClipboardGet", {}),

  getStats: (content: string) =>
    hfdCall<EditorStats>("Stats", { content }),

  windowMinimize: () =>
    hfdCall<{ success: boolean }>("WindowMinimize", {}),

  windowMaximize: () =>
    hfdCall<{ success: boolean }>("WindowMaximize", {}),

  windowUnmaximize: () =>
    hfdCall<{ success: boolean }>("WindowUnmaximize", {}),

  windowToggleMaximize: () =>
    hfdCall<{ maximized: boolean }>("WindowToggleMaximize", {}),

  windowIsMaximized: () =>
    hfdCall<{ maximized: boolean }>("WindowIsMaximized", {}),

  windowClose: () =>
    hfdCall<{ success: boolean }>("WindowClose", {}),

  windowStartDrag: () =>
    hfdCall<{ success: boolean }>("WindowStartDrag", {}),
};

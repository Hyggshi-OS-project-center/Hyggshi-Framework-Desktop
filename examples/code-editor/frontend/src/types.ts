export interface FileTab {
  id: string;
  name: string;
  path?: string;
  content: string;
  language: string;
  isDirty: boolean;
  isUntitled?: boolean;
}

export interface FileNode {
  name: string;
  path: string;
  isDir: boolean;
  size: number;
  language?: string;
  children?: FileNode[];
}

export interface EditorStats {
  lines: number;
  words: number;
  characters: number;
  bytes: number;
}

export interface EditorSettings {
  theme: "hfd-dark" | "hfd-light";
  fontSize: number;
  minimap: boolean;
  wordWrap: "on" | "off";
  tabSize: number;
}

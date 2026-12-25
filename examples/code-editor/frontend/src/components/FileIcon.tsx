import React from "react";
import {
  FileCode,
  FileJson,
  FileText,
  FileSpreadsheet,
  Folder,
  FolderOpen,
  File,
  Terminal,
} from "lucide-react";

interface FileIconProps {
  name: string;
  isDir?: boolean;
  isOpen?: boolean;
  className?: string;
}

export const FileIcon: React.FC<FileIconProps> = ({
  name,
  isDir,
  isOpen,
  className = "w-4 h-4",
}) => {
  if (isDir) {
    return isOpen ? (
      <FolderOpen className={`${className} text-amber-400 shrink-0`} />
    ) : (
      <Folder className={`${className} text-amber-400 shrink-0`} />
    );
  }

  const lower = name.toLowerCase();
  const ext = lower.slice(lower.lastIndexOf("."));

  if (ext === ".go") {
    return <FileCode className={`${className} text-cyan-400 shrink-0`} />;
  }
  if (ext === ".ts" || ext === ".tsx") {
    return <FileCode className={`${className} text-blue-400 shrink-0`} />;
  }
  if (ext === ".js" || ext === ".jsx" || ext === ".mjs") {
    return <FileCode className={`${className} text-yellow-400 shrink-0`} />;
  }
  if (ext === ".json") {
    return <FileJson className={`${className} text-amber-300 shrink-0`} />;
  }
  if (ext === ".html") {
    return <FileCode className={`${className} text-orange-500 shrink-0`} />;
  }
  if (ext === ".css" || ext === ".scss" || ext === ".less") {
    return <FileCode className={`${className} text-sky-400 shrink-0`} />;
  }
  if (ext === ".py") {
    return <FileCode className={`${className} text-emerald-400 shrink-0`} />;
  }
  if (ext === ".rs") {
    return <FileCode className={`${className} text-orange-400 shrink-0`} />;
  }
  if (ext === ".md" || ext === ".txt") {
    return <FileText className={`${className} text-indigo-400 shrink-0`} />;
  }
  if (ext === ".sh" || ext === ".bash" || lower === "dockerfile") {
    return <Terminal className={`${className} text-teal-400 shrink-0`} />;
  }
  if (ext === ".csv" || ext === ".tsv") {
    return <FileSpreadsheet className={`${className} text-green-500 shrink-0`} />;
  }

  return <File className={`${className} text-zinc-400 shrink-0`} />;
};

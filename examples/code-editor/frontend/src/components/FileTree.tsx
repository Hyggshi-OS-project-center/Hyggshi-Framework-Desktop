import React, { useState } from "react";
import { ChevronRight, ChevronDown, RefreshCw, FolderOpen, Plus } from "lucide-react";
import { FileNode } from "../types";
import { FileIcon } from "./FileIcon";

interface FileTreeProps {
  root: FileNode | null;
  activePath?: string;
  onSelectFile: (path: string) => void;
  onOpenFolder: () => void;
  onRefresh: () => void;
  onNewFile: () => void;
}

interface TreeNodeProps {
  node: FileNode;
  level: number;
  activePath?: string;
  onSelectFile: (path: string) => void;
}

const TreeNode: React.FC<TreeNodeProps> = ({
  node,
  level,
  activePath,
  onSelectFile,
}) => {
  const [isOpen, setIsOpen] = useState(level < 1); // Expand first level by default

  const handleClick = (e: React.MouseEvent) => {
    e.stopPropagation();
    if (node.isDir) {
      setIsOpen(!isOpen);
    } else {
      onSelectFile(node.path);
    }
  };

  const isActive = activePath === node.path;

  return (
    <div>
      <div
        onClick={handleClick}
        style={{ paddingLeft: `${Math.max(level * 14 + 10, 10)}px` }}
        className={`flex items-center gap-2 py-1.5 px-2 text-xs cursor-pointer select-none rounded transition-colors group ${
          isActive
            ? "bg-purple-600/25 text-purple-200 font-medium border-l-2 border-purple-500"
            : "text-zinc-300 hover:bg-zinc-800/60 hover:text-white"
        }`}
      >
        {node.isDir ? (
          <span className="text-zinc-400 group-hover:text-zinc-200 w-4 h-4 flex items-center justify-center">
            {isOpen ? <ChevronDown className="w-3.5 h-3.5" /> : <ChevronRight className="w-3.5 h-3.5" />}
          </span>
        ) : (
          <span className="w-4 h-4 flex items-center justify-center" />
        )}

        <FileIcon name={node.name} isDir={node.isDir} isOpen={isOpen} className="w-4 h-4" />
        <span className="truncate">{node.name}</span>
      </div>

      {node.isDir && isOpen && node.children && (
        <div>
          {node.children.map((child) => (
            <TreeNode
              key={child.path}
              node={child}
              level={level + 1}
              activePath={activePath}
              onSelectFile={onSelectFile}
            />
          ))}
          {node.children.length === 0 && (
            <div
              style={{ paddingLeft: `${(level + 1) * 14 + 18}px` }}
              className="py-1 text-[11px] text-zinc-500 italic"
            >
              (empty)
            </div>
          )}
        </div>
      )}
    </div>
  );
};

export const FileTree: React.FC<FileTreeProps> = ({
  root,
  activePath,
  onSelectFile,
  onOpenFolder,
  onRefresh,
  onNewFile,
}) => {
  return (
    <div className="h-full flex flex-col bg-[#141417] border-r border-[#27272a] select-none text-zinc-300 text-xs">
      {/* Explorer header */}
      <div className="flex items-center justify-between px-3 py-2 border-b border-[#27272a] bg-[#16161a]">
        <span className="font-semibold uppercase tracking-wider text-[11px] text-zinc-400">
          Explorer
        </span>
        <div className="flex items-center gap-1">
          <button
            onClick={onNewFile}
            title="New File"
            className="p-1 text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 rounded transition-colors"
          >
            <Plus className="w-3.5 h-3.5" />
          </button>
          <button
            onClick={onOpenFolder}
            title="Open Folder"
            className="p-1 text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 rounded transition-colors"
          >
            <FolderOpen className="w-3.5 h-3.5" />
          </button>
          <button
            onClick={onRefresh}
            title="Refresh Explorer"
            className="p-1 text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 rounded transition-colors"
          >
            <RefreshCw className="w-3.5 h-3.5" />
          </button>
        </div>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-y-auto py-1">
        {root ? (
          <div>
            <div className="px-3 py-1 font-semibold text-zinc-200 text-[11px] flex items-center gap-1.5 uppercase tracking-wide opacity-80">
              <span className="truncate">{root.name}</span>
            </div>
            {root.children && root.children.length > 0 ? (
              root.children.map((child) => (
                <TreeNode
                  key={child.path}
                  node={child}
                  level={0}
                  activePath={activePath}
                  onSelectFile={onSelectFile}
                />
              ))
            ) : (
              <div className="px-4 py-3 text-zinc-500 italic text-center">
                Directory is empty
              </div>
            )}
          </div>
        ) : (
          <div className="h-full flex flex-col items-center justify-center p-4 text-center text-zinc-400 gap-3">
            <FolderOpen className="w-8 h-8 text-zinc-600 stroke-[1.5]" />
            <p className="text-xs">No workspace opened</p>
            <button
              onClick={onOpenFolder}
              className="px-3 py-1.5 bg-purple-600 hover:bg-purple-500 text-white rounded text-xs font-medium transition-colors shadow-sm"
            >
              Open Folder
            </button>
          </div>
        )}
      </div>
    </div>
  );
};

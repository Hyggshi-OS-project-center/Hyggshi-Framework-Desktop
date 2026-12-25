import React from "react";
import { X, Plus, Circle } from "lucide-react";
import { FileTab } from "../types";
import { FileIcon } from "./FileIcon";

interface TabBarProps {
  tabs: FileTab[];
  activeId: string;
  onSelectTab: (id: string) => void;
  onCloseTab: (id: string, e: React.MouseEvent) => void;
  onNewTab: () => void;
}

export const TabBar: React.FC<TabBarProps> = ({
  tabs,
  activeId,
  onSelectTab,
  onCloseTab,
  onNewTab,
}) => {
  return (
    <div className="h-9 bg-[#111113] border-b border-[#27272a] flex items-center select-none overflow-x-auto scrollbar-none">
      <div className="flex items-center h-full">
        {tabs.map((tab) => {
          const isActive = tab.id === activeId;
          return (
            <div
              key={tab.id}
              onClick={() => onSelectTab(tab.id)}
              className={`group flex items-center gap-2 h-full px-3.5 border-r border-[#27272a] text-xs cursor-pointer transition-all relative ${
                isActive
                  ? "bg-[#18181b] text-white font-medium border-t-2 border-t-purple-500"
                  : "bg-[#111113] text-zinc-400 hover:bg-[#161619] hover:text-zinc-200"
              }`}
            >
              <FileIcon name={tab.name} className="w-3.5 h-3.5" />
              <span className="truncate max-w-[140px]">{tab.name}</span>

              {/* Dirty indicator or close button */}
              <div className="w-4 h-4 flex items-center justify-center ml-1">
                {tab.isDirty ? (
                  <Circle className="w-2 h-2 fill-purple-400 text-purple-400 group-hover:hidden" />
                ) : null}
                <button
                  onClick={(e) => onCloseTab(tab.id, e)}
                  title="Close (Ctrl+W)"
                  className={`p-0.5 rounded hover:bg-zinc-700 text-zinc-400 hover:text-white transition-opacity ${
                    tab.isDirty ? "hidden group-hover:block" : "opacity-0 group-hover:opacity-100"
                  } ${isActive ? "opacity-70" : ""}`}
                >
                  <X className="w-3 h-3" />
                </button>
              </div>
            </div>
          );
        })}
      </div>

      <button
        onClick={onNewTab}
        title="New File (Ctrl+N)"
        className="p-1.5 ml-1 text-zinc-400 hover:text-white hover:bg-zinc-800 rounded transition-colors"
      >
        <Plus className="w-3.5 h-3.5" />
      </button>
    </div>
  );
};

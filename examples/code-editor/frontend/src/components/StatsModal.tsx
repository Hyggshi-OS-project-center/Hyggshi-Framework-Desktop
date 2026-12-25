import React from "react";
import { X, FileText, Hash, Type, HardDrive } from "lucide-react";
import { EditorStats } from "../types";

interface StatsModalProps {
  filename: string;
  stats: EditorStats | null;
  onClose: () => void;
}

export const StatsModal: React.FC<StatsModalProps> = ({
  filename,
  stats,
  onClose,
}) => {
  if (!stats) return null;

  return (
    <div className="fixed inset-0 bg-black/60 backdrop-blur-xs flex items-center justify-center z-50 p-4">
      <div className="bg-[#18181b] border border-[#27272a] rounded-xl shadow-2xl w-full max-w-sm overflow-hidden animate-in fade-in zoom-in-95 duration-150">
        <div className="flex items-center justify-between px-4 py-3 border-b border-[#27272a] bg-[#1c1c20]">
          <div className="flex items-center gap-2">
            <FileText className="w-4 h-4 text-purple-400" />
            <span className="font-semibold text-sm text-zinc-200">
              Document Statistics
            </span>
          </div>
          <button
            onClick={onClose}
            className="text-zinc-400 hover:text-white rounded p-1 hover:bg-zinc-800 transition-colors"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="p-4 space-y-3">
          <div className="text-xs text-zinc-400 truncate pb-1">
            File: <span className="font-mono text-zinc-200 font-medium">{filename}</span>
          </div>

          <div className="grid grid-cols-2 gap-2 text-xs">
            <div className="bg-[#131316] p-3 rounded-lg border border-zinc-800 flex items-center gap-3">
              <Hash className="w-5 h-5 text-indigo-400" />
              <div>
                <div className="text-[10px] uppercase tracking-wider text-zinc-500">Lines</div>
                <div className="text-base font-bold text-zinc-100">{stats.lines}</div>
              </div>
            </div>

            <div className="bg-[#131316] p-3 rounded-lg border border-zinc-800 flex items-center gap-3">
              <Type className="w-5 h-5 text-emerald-400" />
              <div>
                <div className="text-[10px] uppercase tracking-wider text-zinc-500">Words</div>
                <div className="text-base font-bold text-zinc-100">{stats.words}</div>
              </div>
            </div>

            <div className="bg-[#131316] p-3 rounded-lg border border-zinc-800 flex items-center gap-3">
              <FileText className="w-5 h-5 text-amber-400" />
              <div>
                <div className="text-[10px] uppercase tracking-wider text-zinc-500">Characters</div>
                <div className="text-base font-bold text-zinc-100">{stats.characters}</div>
              </div>
            </div>

            <div className="bg-[#131316] p-3 rounded-lg border border-zinc-800 flex items-center gap-3">
              <HardDrive className="w-5 h-5 text-pink-400" />
              <div>
                <div className="text-[10px] uppercase tracking-wider text-zinc-500">Size</div>
                <div className="text-base font-bold text-zinc-100">
                  {stats.bytes > 1024
                    ? `${(stats.bytes / 1024).toFixed(1)} KB`
                    : `${stats.bytes} B`}
                </div>
              </div>
            </div>
          </div>
        </div>

        <div className="px-4 py-2.5 bg-[#141417] border-t border-[#27272a] flex justify-end">
          <button
            onClick={onClose}
            className="px-3 py-1 bg-zinc-800 hover:bg-zinc-700 text-zinc-200 text-xs rounded font-medium transition-colors"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  );
};

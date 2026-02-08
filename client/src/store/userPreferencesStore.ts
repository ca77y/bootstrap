import { create } from "zustand";

export const poemTones = ["calm", "bold", "playful"] as const;
export type PoemTone = (typeof poemTones)[number];

interface UserPreferencesState {
  selectedTone: PoemTone;
  draftLine: string;
  setSelectedTone: (tone: PoemTone) => void;
  setDraftLine: (line: string) => void;
  clearDraftLine: () => void;
}

export const useUserPreferencesStore = create<UserPreferencesState>((set) => ({
  selectedTone: "calm",
  draftLine: "",
  setSelectedTone: (tone) => set({ selectedTone: tone }),
  setDraftLine: (line) => set({ draftLine: line }),
  clearDraftLine: () => set({ draftLine: "" }),
}));

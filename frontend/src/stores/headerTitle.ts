import { useEffect } from 'react';
import { create } from 'zustand';

interface HeaderTitleStore {
  title: string | null;
  setTitle: (title: string | null) => void;
}

export const useHeaderTitleStore = create<HeaderTitleStore>()((set) => ({
  title: null,
  setTitle: (title) => set({ title }),
}));

/** Replaces the section name in the app header while the calling page is shown ("Module - Kraamzorg"). */
export function useHeaderTitle(title: string | null | undefined) {
  const setTitle = useHeaderTitleStore((state) => state.setTitle);

  useEffect(() => {
    if (!title) return;

    setTitle(title);
    return () => setTitle(null);
  }, [title, setTitle]);
}

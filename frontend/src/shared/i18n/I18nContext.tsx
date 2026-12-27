import React, { createContext, useCallback, useContext, useEffect, useState } from "react";
import { TRANSLATIONS, type UILang } from "./translations";

interface I18nContextValue {
  lang: UILang;
  setLang: (next: UILang) => void;
  t: (key: string, fallback?: string) => string;
}

const STORAGE_KEY = "krs_ui_lang";

const I18nContext = createContext<I18nContextValue>({
  lang: "en",
  setLang: () => {},
  t: (key, fallback) => fallback ?? key,
});

function detectInitialLang(): UILang {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved === "km" || saved === "en") return saved;
  } catch {
    return "en";
  }
  return "en";
}

export const I18nProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [lang, setLangState] = useState<UILang>(detectInitialLang);

  const setLang = useCallback((next: UILang) => {
    setLangState(next);
    try {
      localStorage.setItem(STORAGE_KEY, next);
    } catch {
      return;
    }
  }, []);

  useEffect(() => {
    document.documentElement.lang = lang;
    document.documentElement.dataset.lang = lang;
  }, [lang]);

  const t = useCallback(
    (key: string, fallback?: string): string => {
      return TRANSLATIONS[lang][key] ?? TRANSLATIONS.en[key] ?? fallback ?? key;
    },
    [lang],
  );

  return (
    <I18nContext.Provider value={{ lang, setLang, t }}>
      {children}
    </I18nContext.Provider>
  );
};

export function useI18n(): I18nContextValue {
  return useContext(I18nContext);
}

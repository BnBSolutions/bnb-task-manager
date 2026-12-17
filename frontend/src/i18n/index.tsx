// Language provider: t(key, vars) and the current locale; the choice is kept in localStorage.
import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from "react";
import { en } from "./en";
import { ro, type DictKey } from "./ro";
import { ru } from "./ru";

export type Lang = "ro" | "ru" | "en";
export const LANGS: { code: Lang; label: string }[] = [
  { code: "ro", label: "RO" },
  { code: "ru", label: "RU" },
  { code: "en", label: "EN" },
];
const dicts = { ro, ru, en };
const locales: Record<Lang, string> = { ro: "ro-RO", ru: "ru-RU", en: "en-GB" };

type T = (key: DictKey, vars?: Record<string, string | number>) => string;

interface I18n {
  lang: Lang;
  locale: string;
  setLang: (l: Lang) => void;
  t: T;
}

const Ctx = createContext<I18n | null>(null);
const STORAGE_KEY = "bnb.lang";

function initialLang(): Lang {
  const saved = localStorage.getItem(STORAGE_KEY);
  if (saved === "ro" || saved === "ru" || saved === "en") return saved;
  const nav = navigator.language.slice(0, 2);
  return nav === "ru" ? "ru" : nav === "en" ? "en" : "ro";
}

export function I18nProvider({ children }: { children: ReactNode }) {
  const [lang, setLangState] = useState<Lang>(initialLang);
  const setLang = useCallback((l: Lang) => {
    localStorage.setItem(STORAGE_KEY, l);
    document.documentElement.lang = l;
    setLangState(l);
  }, []);
  const value = useMemo<I18n>(() => {
    const dict = dicts[lang];
    const t: T = (key, vars) => {
      let s = dict[key] ?? ro[key] ?? key;
      if (vars) for (const [k, v] of Object.entries(vars)) s = s.replace(`{${k}}`, String(v));
      return s;
    };
    return { lang, locale: locales[lang], setLang, t };
  }, [lang, setLang]);
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}

export function useI18n(): I18n {
  const v = useContext(Ctx);
  if (!v) throw new Error("useI18n outside I18nProvider");
  return v;
}

export type { DictKey };

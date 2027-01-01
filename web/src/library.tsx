import {
  createContext,
  useContext,
  useLayoutEffect,
  useState,
  type ReactNode,
  type RefObject,
} from "react";
import {
  ArrowUpRight,
  FileText,
  Globe,
  Languages,
  Plus,
  Search,
  Tag,
} from "lucide-react";
import { Input } from "./ui/input";

const sections = [
  ["Pages", "/manage", FileText],
  ["Tags", "/manage?section=tags", Tag],
  ["Languages", "/manage?section=languages", Languages],
] as const;

export type Section = (typeof sections)[number][0];

export function Topbar({ section }: { section: Section }) {
  return (
    <header className="topbar">
      <nav aria-label="Management">
        {sections.map(([name, href, Icon]) => (
          <a
            key={name}
            href={href}
            aria-current={section === name ? "page" : undefined}
          >
            <Icon />
            {name}
          </a>
        ))}
      </nav>
      <a
        className="site"
        href="/"
        target="_blank"
        rel="noreferrer"
        aria-label="View website"
      >
        <Globe />
        <span>View website</span>
        <ArrowUpRight />
      </a>
      <button id="theme" type="button">
        <span>Dark mode</span>
        <span>Light mode</span>
      </button>
    </header>
  );
}

export type Navigation = {
  busy: boolean;
  dirty: boolean;
  setError: (message: string) => void;
  replace: (url: URL) => Promise<void>;
};
export const NavigationContext = createContext<RefObject<Navigation> | null>(
  null,
);

export function useNavigation(
  busy: boolean,
  setError: Navigation["setError"],
  dirty = false,
) {
  const navigation = useContext(NavigationContext)!;
  useLayoutEffect(() => {
    Object.assign(navigation.current, { busy, dirty, setError });
  }, [navigation, busy, dirty, setError]);
  return navigation;
}

export function Library<T>({
  section,
  items,
  match,
  render,
  create,
  disabled,
}: {
  section: Section;
  items: T[];
  match: (item: T, term: string) => boolean;
  render: (item: T) => ReactNode;
  create?: () => void;
  disabled?: boolean;
}) {
  const [query, search] = useState("");
  const term = query.trim().toLowerCase();
  const filtered = items.filter((item) => match(item, term));
  const pages = section === "Pages";
  const singular = section.toLowerCase().slice(0, -1);
  return (
    <aside className="library">
      {pages && (
        <a className="button new" href="/manage">
          <Plus />
          New page
        </a>
      )}
      {create && (
        <button className="new" disabled={disabled} onClick={create}>
          <Plus />
          New tag
        </button>
      )}
      <label className="search">
        <Search />
        <Input
          type="search"
          placeholder={
            pages ? "Title or slug" : "Search " + section.toLowerCase()
          }
          aria-label={"Find a " + singular}
          value={query}
          onChange={(e) => search(e.target.value)}
        />
      </label>
      <h2>
        {pages ? "Published" : section}
        <span>{items.length}</span>
      </h2>
      <nav aria-label={pages ? "Published pages" : section}>
        {filtered.map(render)}
        {!filtered.length && (
          <p>
            {term
              ? "No matching " + section.toLowerCase() + "."
              : "No " + section.toLowerCase() + " yet."}
          </p>
        )}
      </nav>
    </aside>
  );
}

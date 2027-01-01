import {
  Select,
  SelectTrigger,
  SelectValue,
  SelectContent,
  SelectItem,
} from "./ui/select";
import { useFeedback } from "./feedback";
import {
  Library,
  Topbar,
  NavigationContext,
  useNavigation,
  type Navigation,
  type Section,
} from "./library";
import { Fragment, type ReactNode, useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { clsx } from "clsx";
import {
  ArrowUpRight,
  Check,
  ChevronRight,
  EyeOff,
  FileText,
  History,
  Languages,
  House,
  Tag,
  Upload,
  X,
} from "lucide-react";
import { Input } from "./ui/input";
import { LanguageManager } from "./languages";
import {
  api,
  catalog as loadCatalog,
  readPage,
  type Catalog,
  type Content,
  type Page,
} from "./api";

type Draft = Content & { title?: string; page?: Page; dirty?: boolean };
const empty: Draft = { source: "", format: "markdown" };
const size = (source: string) => new TextEncoder().encode(source).length;

type TagDetail = {
  id: string;
  name: string;
  description: string;
  hidden: boolean;
};

type TagText = Pick<TagDetail, "name" | "description">;
type TagTexts = Record<string, TagText>;

function TagManager({
  site,
  initial,
}: {
  site: Catalog;
  initial: TagDetail[];
}) {
  const [tags, setTags] = useState(initial);
  const [editing, setEditing] = useState<TagDetail>();
  const { feedback, clear, setError, setNotice } = useFeedback();
  const [saving, setSaving] = useState(false);
  useNavigation(saving, setError);

  const [language, setLanguage] = useState("en");
  const [originals, setOriginals] = useState<TagTexts>({});
  const [drafts, setDrafts] = useState<TagTexts>({});
  const [loading, setLoading] = useState(false);
  const requestId = useRef(0);
  const base = !originals.en ? "en" : "";
  const current = drafts[language] ?? { name: "", description: "" };

  useEffect(() => {
    void open(initial[0]);
  }, [initial]);

  async function open(tag?: TagDetail, notice?: string) {
    const request = ++requestId.current;
    setEditing(tag);
    clear();
    if (!notice || !tag || tag.id !== editing?.id) {
      setOriginals({});
      setDrafts({});
      setLanguage("en");
    }
    setLoading(!!tag);

    if (notice) setNotice(notice);
    if (!tag) return;
    try {
      const translated = await api<TagTexts>(
        "tags/" + tag.id + "/translations",
      );
      if (request !== requestId.current) return;
      const key = !translated.en ? "en" : "";
      setOriginals(translated);
      setDrafts({
        ...translated,
        [key]: { name: tag.name, description: tag.description },
      });
      setLanguage(key);
      setLoading(false);
    } catch (e) {
      if (request === requestId.current) setError((e as Error).message);
    }
  }

  async function save(form: HTMLFormElement) {
    setSaving(true);
    clear();
    try {
      const fields = new FormData(form);
      const translations: TagTexts = {};
      for (const [code, text] of Object.entries(drafts)) {
        if (code === base || text === originals[code]) continue;
        if (!text.name.trim() && text.description.trim()) {
          setLanguage(code);
          throw new Error("Enter a translated name or clear both fields.");
        }
        translations[code] = text;
      }
      if (!drafts[base]?.name.trim()) {
        setLanguage(base);
        throw new Error("Enter a name for the original tag.");
      }
      const saved = await api<TagDetail>(
        editing ? "tags/" + editing.id : "tags",
        {
          ...drafts[base],
          translations,
          hidden: !fields.has("visible"),
        },
        editing ? "PUT" : "POST",
      );
      setTags(
        [...tags.filter((t) => t.id !== saved.id), saved].sort((a, b) =>
          a.name.localeCompare(b.name),
        ),
      );
      await open(saved, editing ? "Tag saved." : "Tag created.");
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setSaving(false);
    }
  }

  async function remove(tag: TagDetail) {
    if (
      !confirm(
        'Permanently delete "' +
          tag.name +
          '" and detach it from every page? This cannot be undone.',
      )
    )
      return;
    setSaving(true);
    clear();
    try {
      await api("tags/" + tag.id, {}, "DELETE");
      setTags(tags.filter((t) => t.id !== tag.id));
      await open(tags.find((t) => t.id !== tag.id), "Tag deleted.");
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setSaving(false);
    }
  }

  return (
    <>
      {feedback}
      <Library
        section="Tags"
        items={tags}
        create={() => open()}
        disabled={saving}
        match={(tag, term) => tag.name.toLowerCase().includes(term)}
        render={(tag) => (
          <button
            key={tag.id}
            disabled={saving}
            aria-current={editing?.id === tag.id ? "true" : undefined}
            onClick={() => open(tag)}
          >
            <Tag />
            <span>{tag.name}</span>
            {tag.hidden && <small>Hidden</small>}
          </button>
        )}
      />
      <main className="settings">
        <div className="row heading">
          <h1>{editing?.name ?? "New tag"}</h1>
          {editing && (
            <a
              href={"/tags?tag=" + encodeURIComponent(editing.name)}
              target="_blank"
              rel="noreferrer"
            >
              View tag <ArrowUpRight />
            </a>
          )}
        </div>
        <form
          key={requestId.current}
          onSubmit={(e) => {
            e.preventDefault();
            void save(e.currentTarget);
          }}
        >
          {editing && (
            <label>
              Language
              <Select
                value={language || "_original"}
                disabled={loading || saving}
                onValueChange={(code) =>
                  setLanguage(code === "_original" ? "" : code)
                }
              >
                <SelectTrigger aria-label="Language">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {!base && <SelectItem value="_original">Original</SelectItem>}
                  {site.languages.map((l) => (
                    <SelectItem key={l.code} value={l.code}>
                      {l.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </label>
          )}
          <label>
            Name
            <Input
              name="name"
              disabled={loading || saving}
              required={language === base}
              value={current.name}
              onChange={(e) =>
                setDrafts({
                  ...drafts,
                  [language]: { ...current, name: e.target.value },
                })
              }
            />
          </label>
          <label>
            Description
            <textarea
              name="description"
              disabled={loading || saving}
              value={current.description}
              onChange={(e) =>
                setDrafts({
                  ...drafts,
                  [language]: { ...current, description: e.target.value },
                })
              }
            />
          </label>
          {language !== base && (
            <small>Clear both fields to use the original tag text.</small>
          )}
          <label className="tag-option">
            <input
              type="checkbox"
              name="visible"
              disabled={saving}
              defaultChecked={!editing?.hidden}
            />
            Show in public navigation
          </label>
          <div className="actions">
            {editing && (
              <button
                className="delete-tag"
                type="button"
                disabled={saving}
                onClick={() => remove(editing)}
              >
                Delete tag
              </button>
            )}
            <button
              type="button"
              disabled={saving}
              onClick={() => open(editing)}
            >
              Reset
            </button>
            <button className="primary" disabled={saving || loading}>
              {editing ? "Save changes" : "Create tag"}
            </button>
          </div>
        </form>
      </main>
    </>
  );
}

function Inspector({
  revision,
  close,
  restore,
}: {
  revision: Page;
  close: () => void;
  restore: (p: Page) => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    dialog.current?.showModal();
  }, []);
  return (
    <dialog ref={dialog} onClose={close} aria-labelledby="modal-title">
      <div className="row">
        <h2 id="modal-title">
          Version {revision.version} · {revision.language}
        </h2>
        <button onClick={close} aria-label="Close">
          <X />
        </button>
      </div>
      <textarea aria-label="Revision source" readOnly value={revision.source} />
      <button onClick={() => restore(revision)}>Copy to editor</button>
    </dialog>
  );
}

function Editor({
  translation,
  initial,
  revision,
  site,
  limit,
}: {
  translation?: string;
  initial?: Page;
  revision?: Page;
  site: Catalog;
  limit: number;
}) {
  const [catalog, setCatalog] = useState(site);
  const [slug, setSlug] = useState(initial?.slug ?? "");
  const [language, setLanguage] = useState(() => {
    const preference = document.cookie
      .split("; ")
      .find((item) => item.startsWith("pages.language="))
      ?.split("=")[1];
    return (
      translation ??
      initial?.language ??
      site.languages.find((l) => l.enabled && l.code === preference)?.code ??
      site.languages[0].code
    );
  });
  const [languages, setLanguages] = useState(initial?.languages ?? []);
  const [drafts, setDrafts] = useState<Record<string, Draft>>(
    initial
      ? {
          [initial.language]: { ...initial, page: initial },
          ...(translation && {
            [translation]: { ...empty, format: initial.format },
          }),
        }
      : { "": empty },
  );
  const [tags, setTags] = useState(initial?.tags ?? []);
  const [tagQuery, setTagQuery] = useState("");
  const matches = catalog.tags.filter((name) =>
    name.toLowerCase().includes(tagQuery.trim().toLowerCase()),
  );

  const [busy, setBusy] = useState(false);
  const { feedback, clear, clearNotice, setError, setNotice } = useFeedback(
    new URLSearchParams(location.search).get("published") === "created"
      ? "Page created."
      : "",
  );
  const [selectedRevision, setSelectedRevision] = useState(revision);
  const key = initial ? language : "";
  const draft = drafts[key];
  const bytes = size(draft.source);
  const tagsChanged = !initial && tags.length > 0;
  const title = draft.title ?? "";
  const titleChanged = title !== (draft.page?.title ?? "");
  const dirty =
    Object.values(drafts).some((d) => d.dirty) || tagsChanged || titleChanged;
  const path = "/public/" + slug + "?language=" + encodeURIComponent(language);

  const navigation = useNavigation(busy, setError, dirty);
  useEffect(() => {
    if (!dirty) return;
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [dirty]);

  async function run(task: () => Promise<void>) {
    clear();
    setBusy(true);
    try {
      await task();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Request failed.");
    } finally {
      setBusy(false);
    }
  }
  function edit(changes: Partial<Content & { title: string }>) {
    clearNotice();
    setDrafts({ ...drafts, [key]: { ...draft, ...changes, dirty: true } });
  }
  async function switchTo(lang: string) {
    if (!Object.hasOwn(drafts, lang)) {
      const page = languages.includes(lang)
        ? await readPage(slug, lang)
        : undefined;
      setDrafts({
        ...drafts,
        [lang]: page ? { ...page, page } : { ...empty, format: draft.format },
      });
    }
    setLanguage(lang);

    window.history.replaceState(
      entry,
      "",
      "/manage/" + slug + (languages.includes(lang) ? "?language=" + lang : ""),
    );
    currentURL = location.href;
  }
  function toggleTag(name: string, assigned: boolean) {
    setTags(assigned ? [...tags, name] : tags.filter((t) => t !== name));
    if (!initial) return;
    void run(async () => {
      try {
        await api("pages/" + slug + "/tags", { tag: name, assigned }, "PUT");
        setNotice("Tags updated.");
      } catch (error) {
        setTags(tags);
        throw error;
      }
    });
  }

  const isHome = catalog.home === slug;
  const unpublished = catalog.pages.find((p) => p.slug === slug)?.unpublished;
  async function deletePage() {
    const warning = isHome ? " This will also clear the home page setting." : "";
    if (!confirm(
      `Permanently delete "/${slug}" and all versions in every language?${warning} This cannot be undone.`,
    )) return;
    await api("pages/" + slug, {}, "DELETE");
    await navigation.current.replace(new URL("/manage", location.href));
  }

  async function toggleVisibility() {
    await api("pages/" + slug + "/visibility", { unpublished: !unpublished }, "PUT");
    setCatalog({
      ...catalog,
      pages: catalog.pages.map((p) =>
        p.slug === slug ? { ...p, unpublished: !unpublished } : p,
      ),
    });
    setNotice(unpublished ? "Page published." : "Page unpublished.");
  }

  async function savePage() {
    const payload = {
      slug,
      title: titleChanged ? title : undefined,
      language,
      format: draft.format,
      source: draft.source,
      tags: tagsChanged ? tags : undefined,
    };
    await api(initial ? "pages/" + slug + "/versions" : "pages", payload);
    if (!initial) {
      const url = new URL("/manage/" + slug.trim(), location.href);
      url.searchParams.set("published", "created");
      await navigation.current.replace(url);
      return;
    }
    setNotice("Saved. Updating version history…");
    const page = await readPage(slug, language);
    setDrafts({ ...drafts, [key]: { ...page, page } });

    document.title = (page.title || slug) + " · Pages";
    setLanguages(page.languages);
    setTags(page.tags);
    setTagQuery("");
    window.history.replaceState(
      entry,
      "",
      "/manage/" + slug + "?language=" + language,
    );
    currentURL = location.href;
    setNotice("Version " + page.version + " saved.");
    setCatalog(await loadCatalog());
  }
  return (
    <>
      {feedback}
      <Library
        section="Pages"
        items={catalog.pages}
        match={({ title, slug }, term) =>
          title.toLowerCase().includes(term) ||
          slug.toLowerCase().includes(term)
        }
        render={({ slug, title, unpublished }) => (
          <a
            key={slug}
            href={"/manage/" + slug}
            title={slug}
            aria-current={initial?.slug === slug ? "page" : undefined}
          >
            {unpublished ? <EyeOff aria-label="Unpublished" /> : <FileText />}
            <span>{title || slug}</span>
            {slug === catalog.home && <House aria-label="Home page" />}
          </a>
        )}
      />
      <main>
        <fieldset disabled={busy} className="canvas">
          <section className="writing">
            {initial ? (
              <div className="row heading">
                <h1>{title || slug}</h1>
                {draft.page && !unpublished && (
                  <a href={path} target="_blank" rel="noreferrer">
                    View page <ArrowUpRight />
                  </a>
                )}
              </div>
            ) : (
              <>
                <h1>New page</h1>
                <label htmlFor="slug">Page path</label>
                <div className="slug">
                  <span>/public/</span>
                  <Input
                    id="slug"
                    autoComplete="off"
                    placeholder="my-first-post"
                    maxLength={100}
                    value={slug}
                    onChange={(e) => setSlug(e.target.value)}
                  />
                </div>
                <small>
                  Lowercase letters, numbers and single hyphens.
                </small>
              </>
            )}
            <label htmlFor="title">Page title</label>
            <Input
              id="title"
              placeholder="Defaults to the page path"
              value={title}
              onChange={(e) => edit({ title: e.target.value })}
            />
            <div className="paper">
              <div className="row">
                <label htmlFor="source">Source</label>
                <Select
                  value={draft.format}
                  onValueChange={(format) =>
                    edit({ format: format as Content["format"] })
                  }
                >
                  <SelectTrigger id="format" aria-label="Format">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="markdown">Markdown</SelectItem>
                    <SelectItem value="html">HTML</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <textarea
                id="source"
                placeholder={
                  draft.format === "markdown"
                    ? "Start writing in Markdown…"
                    : "Paste a self-contained HTML document…"
                }
                spellCheck={false}
                value={draft.source}
                onChange={(e) => edit({ source: e.target.value })}
              />
              <div className="row footer">
                <span>
                  {draft.dirty || titleChanged
                    ? "Unsaved changes"
                    : draft.page
                      ? "Version " + draft.page.version
                      : "Draft"}
                </span>
                <span className={clsx(bytes > limit && "over")}>
                  {bytes.toLocaleString()} / {limit.toLocaleString()} bytes
                </span>
                <button
                  className="primary"
                  disabled={busy || bytes > limit}
                  onClick={() => run(savePage)}
                >
                  <Upload />
                  {initial ? "Save" : "Create"}
                </button>
              </div>
            </div>
          </section>
          <aside className="details">
            {initial && (
              <section>
                <h2>{unpublished ? "Unpublished" : "Published"}</h2>
                <button onClick={() => run(toggleVisibility)}>
                  {unpublished ? "Publish page" : "Unpublish page"}
                </button>
                <small>
                  {unpublished
                    ? "Publishing shows the latest saved version in each enabled language."
                    : "Unpublishing hides all translations and keeps version history."}
                  {isHome && " While hidden, the home page shows the page list."}
                </small>
              </section>
            )}
            <section>
              <h2>
                <Languages />
                Language
              </h2>
              <Select
                value={language}
                disabled={busy}
                onValueChange={(code) => {
                  if (initial) void run(() => switchTo(code));
                  else setLanguage(code);
                }}
              >
                <SelectTrigger aria-label="Page language">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {site.languages.map((l) => (
                    <SelectItem key={l.code} value={l.code}>
                      {l.name} ({l.code}){!l.enabled && " · Disabled"}
                      {initial && !languages.includes(l.code) && " · New"}
                      {drafts[l.code]?.dirty && " •"}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              {initial && !languages.includes(language) && (
                <small>Save to add this translation.</small>
              )}
            </section>
            <section>
              <h2>
                <Tag />
                Tags
              </h2>
              <Input
                type="search"
                aria-label="Search tags"
                placeholder="Search tags"
                value={tagQuery}
                onChange={(e) => setTagQuery(e.target.value)}
              />
              <div
                className="tag-options"
                role="group"
                aria-label="Available tags"
              >
                {matches.map((name) => (
                  <label key={name} className="tag-option">
                    <input
                      type="checkbox"
                      checked={tags.includes(name)}
                      onChange={(e) => toggleTag(name, e.target.checked)}
                    />
                    {name}
                  </label>
                ))}
                {!matches.length && (
                  <small>
                    {catalog.tags.length
                      ? "No matching tags."
                      : "Create tags in Manage tags first."}
                  </small>
                )}
              </div>
              <small>
                {initial
                  ? "Changes save immediately."
                  : "Saved when you create the page."}{" "}
                Shared by all translations.
              </small>
            </section>
            {initial && (
              <section>
                <h2>
                  <House />
                  Home page
                </h2>
                {isHome && (
                  <span className="home">
                    <Check />
                    Current home page
                  </span>
                )}
                <button
                  onClick={() =>
                    run(async () => {
                      const { home } = await api<{ home: string }>(
                        "home",
                        isHome ? {} : { slug },
                        isHome ? "DELETE" : "PUT",
                      );
                      setCatalog({ ...catalog, home });
                      setNotice(
                        home
                          ? "Home page updated."
                          : "Home page unset. The site now shows the page list.",
                      );
                    })
                  }
                >
                  {isHome ? "Unset home page" : "Set as home page"}
                </button>
              </section>
            )}
            <section>
              <h2>
                <History />
                Version history
              </h2>
              {draft.page ? (
                draft.page.versions.map((v) => (
                  <button
                    className="version"
                    key={v.version}
                    onClick={() =>
                      run(async () =>
                        setSelectedRevision(
                          await readPage(slug, language, v.version),
                        ),
                      )
                    }
                  >
                    <span>
                      Version {v.version}
                      {v.version === draft.page?.version ? " · Live" : ""}
                      <small>{v.publishedAt.slice(0, 16)} UTC</small>
                    </span>
                    <ChevronRight />
                  </button>
                ))
              ) : (
                <small>History starts when you create the page.</small>
              )}
            </section>
            {initial && (
              <section>
                <button className="delete-page" onClick={() => run(deletePage)}>
                  Delete page
                </button>
              </section>
            )}
          </aside>
        </fieldset>
      </main>
      {selectedRevision && (
        <Inspector
          revision={selectedRevision}
          close={() => setSelectedRevision(undefined)}
          restore={(p) => {
            if (
              !draft.dirty ||
              confirm("Replace your unpublished text with this revision?")
            ) {
              edit({ source: p.source, format: p.format });
              setSelectedRevision(undefined);
            }
          }}
        />
      )}
    </>
  );
}

function warn(event: BeforeUnloadEvent) {
  event.preventDefault();
  event.returnValue = true;
}

async function loadEditor(url: URL) {
  const slug = url.pathname.split("/")[2] ?? "";
  const language = url.searchParams.get("language") ?? "";
  const version = Number(url.searchParams.get("version"));
  const [site, initial, revision] = await Promise.all([
    loadCatalog(),
    slug ? readPage(slug, language) : undefined,
    slug && version ? readPage(slug, language, version) : undefined,
  ]);
  const target = url.searchParams.get("translate");
  if (
    initial &&
    !language &&
    !version &&
    target &&
    site.languages.some((l) => l.code === target)
  ) {
    // A translation may have been published since the list was opened.
    if (initial.languages.includes(target)) {
      return { site, initial: await readPage(slug, target) };
    }
    return { site, initial, translation: target };
  }
  return { site, initial, revision };
}

const root = document.getElementById("editor")!;
const app = createRoot(root);
let currentURL = location.href;
let navigationId = 0;
let entry = history.state ?? 0;
history.replaceState(entry, "");

// Undo a cancelled or failed Back/Forward without dropping forward entries.
function restoreEntry() {
  const offset = entry - history.state;
  if (offset) history.go(offset);
}

type View = {
  section: Section;
  title: string;
  slug?: string;
  content: ReactNode;
};

async function loadView(url: URL): Promise<View> {
  const section = url.pathname === "/manage" && url.searchParams.get("section");
  if (section === "languages") {
    const site = await loadCatalog();
    return {
      section: "Languages",
      title: "Languages",
      content: <LanguageManager site={site} />,
    };
  }
  if (section === "tags") {
    const [site, tags] = await Promise.all([
      loadCatalog(),
      api<TagDetail[]>("tags"),
    ]);
    return {
      section: "Tags",
      title: "Tags",
      content: <TagManager site={site} initial={tags} />,
    };
  }
  const data = await loadEditor(url);
  return {
    section: "Pages",
    title: data.initial?.title || data.initial?.slug || "New page",
    slug: data.initial?.slug,
    content: <Editor {...data} limit={Number(root.dataset.limit)} />,
  };
}

function Workspace({ initial }: { initial: View }) {
  const [view, setView] = useState(initial);
  const [viewId, setViewId] = useState(0);
  const [opening, setOpening] = useState(false);
  const navigation = useRef<Navigation>({
    busy: false,
    dirty: false,
    setError: () => {},
    replace: (url) => navigate(url, "replace"),
  });
  useEffect(() => {
    root.dataset.slug = view.slug ?? "";
    document.title = view.title + " · Pages";
  }, [view]);
  async function navigate(url: URL, mode: "push" | "replace" | "back") {
    const { busy, dirty, setError } = navigation.current;
    if (busy && mode !== "replace") {
      if (mode === "back") restoreEntry();
      return;
    }
    const id = ++navigationId;
    if (
      mode !== "replace" &&
      dirty &&
      !confirm("Discard unpublished changes?")
    ) {
      if (mode === "back") restoreEntry();
      setOpening(false);
      return;
    }
    setOpening(true);
    try {
      const data = await loadView(url);
      if (id !== navigationId) return;
      if (mode === "push") history.pushState(entry + 1, "", url);
      if (mode === "replace") history.replaceState(entry, "", url);
      currentURL = location.href;
      entry = history.state;
      setView(data);
      setViewId(id);
      setOpening(false);
      window.scrollTo(0, 0);
    } catch (error) {
      if (id !== navigationId) return;
      if (mode === "back") restoreEntry();
      setOpening(false);
      if (mode === "replace") {
        // The change was saved. Retry the destination without submitting twice.
        window.removeEventListener("beforeunload", warn);
        location.replace(url);
        return;
      }
      setError(error instanceof Error ? error.message : "Could not load page.");
    }
  }

  useEffect(() => {
    function traverse() {
      if (history.state === entry && location.href === currentURL && !opening)
        return;
      void navigate(new URL(location.href), "back");
    }
    window.addEventListener("popstate", traverse);
    return () => window.removeEventListener("popstate", traverse);
  });

  return (
    <div
      className="workspace"
      inert={opening}
      aria-busy={opening}
      onClick={(event) => {
        if (
          event.button ||
          event.metaKey ||
          event.ctrlKey ||
          event.shiftKey ||
          event.altKey
        )
          return;
        const link = (event.target as Element).closest<HTMLAnchorElement>(
          ".topbar nav a, .library a, .untranslated-pages a",
        );
        if (!link || event.defaultPrevented || link.target) return;
        event.preventDefault();
        if (link.matches(".topbar [aria-current]")) return;
        void navigate(new URL(link.href), "push");
      }}
    >
      <Topbar section={view.section} />
      <NavigationContext.Provider value={navigation}>
        <Fragment key={viewId}>{view.content}</Fragment>
      </NavigationContext.Provider>
    </div>
  );
}

loadView(new URL(currentURL))
  .then((initial) => app.render(<Workspace initial={initial} />))
  .catch((error) => {
    console.error(error);
    root.innerHTML =
      '<p role="alert">Could not load the editor. <a href="">Retry</a></p>';
  });

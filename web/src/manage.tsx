import { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { clsx } from "clsx";
import {
  ArrowUpRight,
  BookOpen,
  Check,
  ChevronRight,
  Eye,
  FileText,
  Globe,
  History,
  House,
  Languages,
  Plus,
  Search,
  Tag,
  Upload,
  X,
} from "lucide-react";
import { Input } from "./ui/input";
import { api, readPage, type Catalog, type Content, type Page } from "./api";

type Draft = Content & { page?: Page; dirty?: boolean };
type Modal = { html: string } | { revision: Page };
const empty: Draft = { source: "", format: "markdown" };
const size = (source: string) => new TextEncoder().encode(source).length;

function Library({ catalog, current }: { catalog: Catalog; current: string }) {
  const [query, search] = useState("");
  const term = query.trim().toLowerCase();
  const pages = catalog.pages.filter(
    ({ slug, title }) =>
      title.toLowerCase().includes(term) || slug.toLowerCase().includes(term),
  );
  return (
    <aside className="library">
      <div className="brand">
        <BookOpen size={24} />
        Pages
      </div>
      <a className="button new" href="/manage">
        <Plus />
        New page
      </a>
      <a className="button" href="/manage?section=tags" target="_self">
        <Tag />Manage tags
      </a>
      <label className="search">
        <Search />
        <Input
          type="search"
          placeholder="Title or slug"
          aria-label="Find a page"
          value={query}
          onChange={(e) => search(e.target.value)}
        />
      </label>
      <h2>
        Published <span>{catalog.pages.length}</span>
      </h2>
      <nav aria-label="Published pages">
        {pages.map(({ slug, title }) => (
          <a
            key={slug}
            href={"/manage/" + slug}
            title={slug}
            aria-current={current === slug ? "page" : undefined}
          >
            <FileText />
            <span>{title || slug}</span>
            {slug === catalog.home && <House aria-label="Home page" />}
          </a>
        ))}
        {!pages.length && (
          <p>{query ? "No matching pages." : "Your pages will appear here."}</p>
        )}
      </nav>
      <a className="site" href="/" target="_blank" rel="noreferrer">
        <Globe />
        View website
        <ArrowUpRight />
      </a>
    </aside>
  );
}

function ThemeButton() {
  return (
    <button id="theme" type="button">
      <span>Dark mode</span>
      <span>Light mode</span>
    </button>
  );
}

type TagDetail = { id: string; name: string; description: string; hidden: boolean };

function TagManager({ site, initial }: { site: Catalog; initial: TagDetail[] }) {
  const [tags, setTags] = useState(initial);
  const [editing, setEditing] = useState<TagDetail>();
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const dialog = useRef<HTMLDialogElement>(null);

  function open(tag?: TagDetail) {
    setEditing(tag);
    setError("");
    dialog.current?.showModal();
  }

  async function save(form: HTMLFormElement) {
    setSaving(true);
    setError("");
    try {
      const fields = new FormData(form);
      const saved = await api<TagDetail>(
        editing ? "tags/" + editing.id : "tags",
        { name: fields.get("name"), description: fields.get("description"), hidden: !fields.has("visible") },
        editing ? "PUT" : "POST",
      );
      setTags([...tags.filter(t => t.id !== saved.id), saved].sort(
        (a, b) => a.name.localeCompare(b.name),
      ));
      dialog.current?.close();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setSaving(false);
    }
  }

  async function remove(tag: TagDetail) {
    if (!confirm('Permanently delete "' + tag.name + '" and detach it from every page? This cannot be undone.')) return;
    setSaving(true);
    setError("");
    try {
      await api("tags/" + tag.id, {}, "DELETE");
      setTags(tags.filter(t => t.id !== tag.id));
      dialog.current?.close();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="workspace">
      <Library catalog={site} current="" />
      <main className="tag-manager">
        <div className="toolbar row">
          <h1>Tags</h1>
          <div className="actions">
            <button className="primary" onClick={() => open()}><Plus />New tag</button>
            <ThemeButton />
          </div>
        </div>
        {!tags.length && <p>No tags yet. Choose New tag to create one.</p>}
        {tags.map(tag => (
          <section key={tag.id}>
            <div className="row">
              <a href={"/tags?tag=" + encodeURIComponent(tag.name)}>{tag.name} <ArrowUpRight /></a>
              <div className="actions">
                {tag.hidden && <small>Hidden from navigation</small>}
                <button onClick={() => open(tag)}>Edit</button>
              </div>
            </div>
            {tag.description && <p>{tag.description}</p>}
          </section>
        ))}
        <dialog ref={dialog} aria-labelledby="tag-title" onCancel={e => {
          if (saving) e.preventDefault();
        }} onClose={() => dialog.current?.querySelector("form")?.reset()}>
          <form key={editing?.id ?? "new"} onSubmit={e => {
            e.preventDefault();
            void save(e.currentTarget);
          }}>
            <h2 id="tag-title">{editing ? "Edit tag" : "New tag"}</h2>
            <label>Name<Input name="name" required defaultValue={editing?.name} /></label>
            <label>Description<textarea name="description" defaultValue={editing?.description} /></label>
            <label className="tag-option">
              <input type="checkbox" name="visible" defaultChecked={!editing?.hidden} />
              Show in public navigation
            </label>
            {error && <p role="alert">{error}</p>}
            <div className="actions">
              {editing && (
                <button className="delete-tag" type="button" disabled={saving} onClick={() => remove(editing)}>
                  Delete tag
                </button>
              )}
              <button type="button" disabled={saving} onClick={() => dialog.current?.close()}>Cancel</button>
              <button className="primary" disabled={saving}>{editing ? "Save changes" : "Create tag"}</button>
            </div>
          </form>
        </dialog>
      </main>
    </div>
  );
}

function Inspector({
  modal,
  close,
  restore,
}: {
  modal: Modal;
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
          {"html" in modal
            ? "Preview"
            : "Version " +
              modal.revision.version +
              " · " +
              modal.revision.language}
        </h2>
        <button onClick={close} aria-label="Close">
          <X />
        </button>
      </div>
      {"html" in modal ? (
        <>
          <iframe sandbox="" title="Draft preview" srcDoc={modal.html} />
          <small>Scripts are disabled in preview.</small>
        </>
      ) : (
        <>
          <textarea
            aria-label="Revision source"
            readOnly
            value={modal.revision.source}
          />
          <button onClick={() => restore(modal.revision)}>
            Copy to editor
          </button>
        </>
      )}
    </dialog>
  );
}

function Editor({
  initial,
  revision,
  site,
  limit,
}: {
  initial?: Page;
  revision?: Page;
  site: Catalog;
  limit: number;
}) {
  const [catalog, setCatalog] = useState(site);
  const [slug, setSlug] = useState(initial?.slug ?? "");
  const savedTitle = useRef(initial?.title ?? "");
  const [title, setTitle] = useState(initial?.title ?? "");
  const [language, setLanguage] = useState(initial?.language ?? "");
  const [languages, setLanguages] = useState(initial?.languages ?? []);
  const [drafts, setDrafts] = useState<Record<string, Draft>>(
    initial ? { [language]: { ...initial, page: initial } } : { "": empty },
  );
  const [tags, setTags] = useState(initial?.tags ?? []);
  const [tagQuery, setTagQuery] = useState("");
  const matches = catalog.tags.filter(name =>
    name.toLowerCase().includes(tagQuery.trim().toLowerCase()),
  );
  const [adding, setAdding] = useState(false);
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState(
    new URLSearchParams(location.search).get("published") === "created"
      ? "Page published."
      : "",
  );
  const [error, setError] = useState("");
  const [modal, setModal] = useState<Modal | undefined>(revision ? { revision } : undefined);
  const key = initial ? language : "";
  const draft = drafts[key];
  const bytes = size(draft.source);
  const tagsChanged = !initial && tags.length > 0;
  const titleChanged = title !== savedTitle.current;
  const dirty = Object.values(drafts).some((d) => d.dirty) || tagsChanged || titleChanged;
  const path = "/public/" + slug + "?language=" + encodeURIComponent(language);

  const [opening, setOpening] = useState(false);
  useEffect(() => {
    if (!dirty) return;
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [dirty]);

  async function openPage(url: URL, mode: "push" | "replace" | "back") {
    if (busy && mode !== "replace") {
      if (mode === "back") restoreEntry();
      return;
    }
    const id = ++navigationId;
    if (mode !== "replace" && dirty && !confirm("Discard unpublished changes?")) {
      if (mode === "back") restoreEntry();
      setOpening(false);
      return;
    }
    setOpening(true);
    try {
      const data = await loadEditor(url);
      if (id !== navigationId) return;
      if (mode === "push") history.pushState(entry + 1, "", url);
      if (mode === "replace") history.replaceState(entry, "", url);
      showEditor(data);
      window.scrollTo(0, 0);
    } catch (error) {
      if (id !== navigationId) return;
      if (mode === "back") restoreEntry();
      setOpening(false);
      if (mode === "replace") {
        // Creation succeeded. Retry the destination without submitting twice.
        window.removeEventListener("beforeunload", warn);
        location.replace(url);
        return;
      }
      setError(error instanceof Error ? error.message : "Could not load page.");
    }
  }

  useEffect(() => {
    function traverse() {
      if (history.state === entry && location.href === currentURL && !opening) return;
      void openPage(new URL(location.href), "back");
    }
    window.addEventListener("popstate", traverse);
    return () => window.removeEventListener("popstate", traverse);
  });

  async function run(task: () => Promise<void>) {
    setError("");
    setNotice("");
    setBusy(true);
    try {
      await task();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Request failed.");
    } finally {
      setBusy(false);
    }
  }
  function edit(changes: Partial<Content>) {
    setNotice("");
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
    setCode("");
    setAdding(false);
    window.history.replaceState(
      entry,
      "",
      "/manage/" + slug + (languages.includes(lang) ? "?language=" + lang : ""),
    );
    currentURL = location.href;
  }
  function toggleTag(name: string, assigned: boolean) {
    setTags(assigned ? [...tags, name] : tags.filter(t => t !== name));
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

  async function publish() {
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
      await openPage(url, "replace");
      return;
    }
    setNotice("Published. Updating version history…");
    const page = await readPage(slug, language);
    setDrafts({ ...drafts, [key]: { ...page, page } });
    savedTitle.current = page.title;
    setTitle(page.title);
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
    setNotice("Version " + page.version + " published.");
    setCatalog(await api<Catalog>("pages"));
  }
  async function preview() {
    const html =
      draft.format === "markdown"
        ? (await api<{ html: string }>("preview", { source: draft.source }))
            .html
        : draft.source;
    setModal({
      html:
        draft.format === "markdown"
          ? '<meta name="color-scheme" content="light dark">' + html
          : html,
    });
  }

  return (
    <div
      className="workspace"
      inert={opening}
      aria-busy={opening}
      onClick={(event) => {
        if (event.button || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
        const link = (event.target as Element).closest<HTMLAnchorElement>(
          ".library a[href]:not([target])",
        );
        if (!link) return;
        event.preventDefault();
        void openPage(new URL(link.href), "push");
      }}
    >
      <Library catalog={catalog} current={initial?.slug ?? ""} />
      <main>
        <div className="toolbar row">
          <div className="crumb">
            <FileText />
            Pages
            <ChevronRight />
            <strong>{initial ? title || slug : "New page"}</strong>
          </div>
          <div className="actions">

            <button
              onClick={() => run(preview)}
              disabled={busy || !draft.source}
            >
              <Eye />
              Preview
            </button>
            <button
              className="primary"
              disabled={busy || bytes > limit}
              onClick={() => run(publish)}
            >
              <Upload />
              {initial ? "Publish version" : "Publish page"}
            </button>
            <ThemeButton />
          </div>
        </div>
        {error && <p role="alert">{error}</p>}
        {notice && <p role="status">{notice}</p>}
        <fieldset disabled={busy} className="canvas">
          <section className="writing">
            {initial ? (
              <div className="row heading">
                <h1>{title || slug}</h1>
                {draft.page && (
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
                    placeholder="my-first-post"
                    maxLength={100}
                    value={slug}
                    onChange={(e) => setSlug(e.target.value)}
                  />
                </div>
                <small>
                  Use lowercase letters, numbers and single hyphens.
                </small>
              </>
            )}
            <label htmlFor="title">Page title</label>
            <Input
              id="title"
              placeholder="Defaults to the page path"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
            />
            <div className="paper">
              <div className="row">
                <label htmlFor="source">Source</label>
                <select
                  id="format"
                  aria-label="Format"
                  value={draft.format}
                  onChange={(e) =>
                    edit({ format: e.target.value as Content["format"] })
                  }
                >
                  <option value="markdown">Markdown</option>
                  <option value="html">HTML</option>
                </select>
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
                    ? "Unpublished changes"
                    : draft.page
                      ? "Version " + draft.page.version
                      : "Draft"}
                </span>
                <span className={clsx(bytes > limit && "over")}>
                  {bytes.toLocaleString()} / {limit.toLocaleString()} bytes
                </span>
              </div>
            </div>
          </section>
          <aside className="details">
            <section>
              <h2>
                <Languages />
                Language
              </h2>
              {!initial ? (
                <>
                  <Input
                    aria-label="Language code"
                    placeholder="en"
                    value={language}
                    onChange={(e) => setLanguage(e.target.value)}
                  />
                  <small>Optional language code, e.g. en or pt-BR.</small>
                </>
              ) : (
                <>
                  <div className="chips">
                    {[...new Set([...languages, ...Object.keys(drafts)])].map(
                      (lang) => (
                        <button
                          key={lang}
                          aria-pressed={lang === language}
                          onClick={() => run(() => switchTo(lang))}
                        >
                          {lang}
                          {drafts[lang]?.dirty && " •"}
                        </button>
                      ),
                    )}
                  </div>
                  {adding ? (
                    <form
                      onSubmit={(e) => {
                        e.preventDefault();
                        run(() => switchTo(code.trim().toLowerCase()));
                      }}
                    >
                      <Input
                        required
                        autoFocus
                        aria-label="Translation language"
                        placeholder="e.g. ru"
                        pattern="[a-zA-Z]{2,8}(-[a-zA-Z0-9]{1,8})*"
                        value={code}
                        onChange={(e) => setCode(e.target.value)}
                      />
                      <button aria-label="Open translation">
                        <Check />
                      </button>
                    </form>
                  ) : (
                    <button className="link" onClick={() => setAdding(true)}>
                      <Plus />
                      Add translation
                    </button>
                  )}
                </>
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
                onChange={e => setTagQuery(e.target.value)}
              />
              <div className="tag-options" role="group" aria-label="Available tags">
                {matches.map(name => (
                  <label key={name} className="tag-option">
                    <input
                      type="checkbox"
                      checked={tags.includes(name)}
                      onChange={e => toggleTag(name, e.target.checked)}
                    />
                    {name}
                  </label>
                ))}
                {!matches.length && <small>{catalog.tags.length
                  ? "No matching tags."
                  : "Create tags in Manage tags first."}</small>}
              </div>
              <small>
                {initial ? "Changes save immediately." : "Saved on first publish."} Shared by all translations.
              </small>
            </section>
            {initial && (
              <section>
                <h2>
                  <House />
                  Home page
                </h2>
                {catalog.home === slug ? (
                  <span className="home">
                    <Check />
                    Current home page
                  </span>
                ) : (
                  <button
                    onClick={() =>
                      run(async () => {
                        await api("home", { slug }, "PUT");
                        setCatalog({ ...catalog, home: slug });
                        setNotice("Home page updated.");
                      })
                    }
                  >
                    Set as home page
                  </button>
                )}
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
                        setModal({
                          revision: await readPage(slug, language, v.version),
                        }),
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
                <small>History starts when you publish.</small>
              )}
            </section>
          </aside>
        </fieldset>
      </main>
      {modal && (
        <Inspector
          modal={modal}
          close={() => setModal(undefined)}
          restore={(p) => {
            if (
              !draft.dirty ||
              confirm("Replace your unpublished text with this revision?")
            ) {
              edit({ source: p.source, format: p.format });
              setModal(undefined);
            }
          }}
        />
      )}
    </div>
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
    api<Catalog>("pages"),
    slug ? readPage(slug, language) : undefined,
    slug && version ? readPage(slug, language, version) : undefined,
  ]);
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

function showEditor(data: Awaited<ReturnType<typeof loadEditor>>) {
  currentURL = location.href;
  entry = history.state;
  root.dataset.slug = data.initial?.slug ?? "";
  document.title = (data.initial?.title || data.initial?.slug || "New page") + " · Pages";
  app.render(
    <Editor key={navigationId} {...data} limit={Number(root.dataset.limit)} />,
  );
}

async function start() {
  const url = new URL(currentURL);
  if (url.pathname === "/manage" && url.searchParams.get("section") === "tags") {
    const [site, tags] = await Promise.all([api<Catalog>("pages"), api<TagDetail[]>("tags")]);
    document.title = "Tags · Pages";
    app.render(<TagManager site={site} initial={tags} />);
  } else {
    showEditor(await loadEditor(url));
  }
}

start().catch((error) => {
  console.error(error);
  root.innerHTML = '<p role="alert">Could not load the editor. <a href="">Retry</a></p>';
});

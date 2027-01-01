# Pages V2 — a personal website

The goal is to use Pages for a personal website with a blog and other sections. Keep the
existing publishing workflow and let visitors discover pages through public tags,
starting from a home page chosen by the publisher.

This document describes the direction for V2. See the [README](../README.md) for current
behavior and [the original concept](about.md) for background.

## Publishing and navigation

1. In `/manage`, choose a path, paste Markdown or self-contained HTML, and publish as
   today. Keep stable page links and revision history.
2. Select any number of tags for the page. A post tagged 'tag1' and 'tag2' appears under
   both. Show tags in the public top bar so visitors can open either section and browse
   its pages without access to `/manage`.
3. Add translations to the same page. A visitor can choose a language and read that page
   in the selected language. For example, switching from English to Russian on a post
   opens the Russian version of that post. Publishing a correction to the English text
   should leave the Russian text intact.
4. Choose one published page as the main page. The publisher can change this choice
   without changing the links to either page.

## Public URLs

| Route            | Today                     | V2                                                          |
| ---------------- | ------------------------- | ----------------------------------------------------------- |
| `/`              | Redirects to `/manage`    | Redirects to the selected main page, e.g. `/public/welcome` |
| `/hosted/{slug}` | Serves the published page | Doesn't work anymore                                        |
| `/public/{slug}` | Unused                    | Serves the published page                                   |
| `/manage`        | Publisher interface       | Remains separate from public navigation                     |

## Frontend and deployment

The preferred direction is to statically export a Next.js frontend and embed the
exported files in the Go binary. Keep Go and SQLite responsible for live content.
Publishing a page, adding a translation, changing tags, or selecting a new main page
should take effect without rebuilding the frontend or binary.

One approach is for Go to handle redirects and requests for arbitrary page slugs, serve
the embedded interface, and expose published content and navigation data to it. Keep
management operations under the protected `/manage` routes.

Self-contained HTML pages can run JavaScript in a sandbox today. Preserve that isolation
when adding the top bar and language selector. One option is to keep those controls in
the site interface and display the HTML document in a sandboxed frame.

## Later additions

- Let publishers embed images and YouTube videos in both Markdown and HTML. Markdown
  currently disables raw HTML. Consider dedicated embed syntax for videos so publishers
  can include them while keeping that default.
- Support a gallery view for a tag. For example, opening **Photography** in the top bar
  could show a grid of pictures.

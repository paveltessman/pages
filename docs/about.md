# Static page hosting

This app provides a stable URL for sharing a self-contained HTML page. A publisher pastes
the source into a management UI, chooses a path, and sends the resulting link to
colleagues. The publisher can update the page at the same URL while keeping its earlier
versions.

## Publishing workflow

1. Deploy the app at a domain such as `pages.example.com` and open `/manage`.
2. Create a page, enter a path such as `llm-cost-calculator`, and paste the full HTML
   document.
3. Publish and share `https://pages.example.com/hosted/llm-cost-calculator`.
4. Open the page in `/manage` to edit its source or inspect its version history.
   Publishing an edit updates what visitors see at the same URL.

## Deployment and browser isolation

The initial sharing model is that anyone who can reach the hosted URL can view the page.
A deployment can restrict `/manage` and its write endpoints through existing
infrastructure, such as a reverse proxy with authentication. Application-level access
controls can come later.

## Future extensions

- Publish Markdown through the same editor and version history, with rendering based on
  the content format.
- Add publisher accounts and per-page viewing permissions for private sharing.
- Add one-click restore if publishers frequently need to republish older versions.

The language, web framework, and deployment platform are open implementation choices.

# RainyinSaiGon

Personal portfolio and blog built with a custom static site generator in Go.
Live at: **https://rainyinsaigon.github.io**

Inspired by [ziap.github.io](https://ziap.github.io)

---

## Stack

- **Generator**: Go (static site generator, no framework)
- **Styling**: Compiled Tailwind CSS with self-hosted Inter and Space Grotesk
- **Deployment**: GitHub Actions -> GitHub Pages (served from `/docs`)

## Project Structure

```
ch1/
 main.go                          # Entry point  calls builder.Build()
 go.mod
 Makefile
 content/
    posts/                       # Blog posts (.md with frontmatter)
    projects/                    # Portfolio projects (.md with frontmatter)
 internal/
     model/model.go               # Post, Project, HomeData types
     parser/parser.go             # Parse .md files + compute read time
     builder/builder.go           # Orchestration: parse -> sort -> render
     renderer/
         renderer.go              # html/template + embed.FS
         templates/               # HTML templates (home, blog, works, about)
         static/style.css         # Animations + post body typography
```

## Local Development

Build the site and serve it locally:

```bash
npm ci
make serve
# opens at http://localhost:8080
```

Or manually:

```bash
npm ci
make generate
python -m http.server 8080 --directory docs
```

## Writing a Post

Create a file in `content/posts/my-post.md`:

```
title: My Post Title
date: 2026-02-28
description: A short summary shown on the blog list page.
---
<p>Your HTML content here.</p>
<h2>A section heading</h2>
<p>More content...</p>
```

Read time is calculated automatically (~200 wpm).

## Adding a Project

Add a Markdown file to `content/projects/`. Its file name becomes the page slug.
For example, `seat-map.md` generates `/works/seat-map/`. The builder includes
each page in the gallery, site search and sitemap. It selects up to three
featured projects for the homepage.

```md
title: Seat map
summary: Find a free seat at a concert.
category: Consumer
stack: Next.js, Go
image: /images/projects/seat-map.webp
code: https://github.com/example/seat-map
demo:
featured: true
---
## The booking flow

Describe a decision in the project and what happened as a result.
```

Put cover images in `internal/renderer/static/images/projects/`. The gallery uses
a 16:9 crop and the detail page displays the full image. Omit unavailable links.
Add `prototype: true` for a demo link to a design prototype, or `status: In progress`
for an unfinished project. Older files with `description` still render.

Run `go test ./...` to check project parsing, generated pages and discovery.
Use `make generate` to build the complete static site with CSS.

## Deployment

Push to `main`  GitHub Actions builds the site and deploys `docs/` automatically.

```bash
git add -A
git commit -m "your message"
git push origin main
```

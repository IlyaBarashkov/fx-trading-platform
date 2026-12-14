---
name: learning-page
description: Write the required learning page in Notion ("Учебник Go") for a stage or PR, explaining the Go features and techniques used and comparing them with Node.js. Use when a PR introduces a new topic, or when asked for a learning or study page.
---

# Learning page in "Учебник Go"

Every stage that introduces a new topic gets a page for the lead, who knows Node.js well and is learning Go. Written in Russian.

- Parent page "Учебник Go": `4360fc1c-ac98-8104-84fe-ff0f20132b0e`
- Title format: `NN. <Тема>`, where NN continues the numbering of existing child pages (fetch the parent to see them).

## Steps

1. Fetch the parent page to find the next number and avoid duplicating a topic. If the topic exists, add a section to that page instead.
2. Collect real code from the PR: the 3–6 snippets that best show the new ideas. Use code from the repo, not invented examples.
3. Create the page with the Notion MCP `create-pages` tool under the parent, with these sections:
   - Callout with the goal and the time needed (reading + exercises).
   - **Что сделали и зачем**: two or three sentences, link to the PR and the Linear issue.
   - **Элементы языка и приёмы**: one subsection per topic, each with a snippet from the PR and an explanation of why it is written this way.
   - **Как это в Node.js**: a table "Node.js | Go | Ключевая разница", then prose for the subtle points.
   - **Типичные ошибки**: what a Node.js developer is likely to get wrong, and which linter or test catches it.
   - **Упражнения**: 3–6 checkboxes, small and runnable in this repo, at least one that modifies real code and runs `make check`.
   - **Ссылки**: official docs first (go.dev, pkg.go.dev), then one good article or book chapter.
4. Add the page link to the PR description and to the Linear issue.

## Quality bar

- Explain "why", not just "what". Prefer one precise comparison over three vague ones.
- Every code block is valid Go from the repo or clearly marked as a sketch.
- Fits ~2 hours of reading plus exercises; split into two pages if longer.

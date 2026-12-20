---
name: learning-page
description: Write the required learning page in Notion ("Учебник C#") for a stage or PR, explaining the C# and .NET features and techniques used and comparing them with TypeScript/Node.js. Use when a PR introduces a new topic, or when asked for a learning or study page.
---

# Learning page in "Учебник C#"

Every stage that introduces a new topic gets a page for the lead, who knows TypeScript/Node.js well (6+ years), has touched C# in Unity, and is learning modern C# and .NET. Written in Russian.

- Parent page "Учебник C#": `43c0fc1c-ac98-8183-9ce3-ee0a27cfa947`
- Title format: `NN. <Тема>`, where NN continues the numbering of existing child pages (fetch the parent to see them).
- The old Go pages live under "Архив: Учебник Go". Do not add to them.

## Steps

1. Fetch the parent page to find the next number and avoid duplicating a topic. If the topic exists, add a section to that page instead.
2. Collect real code from the PR: the 3–6 snippets that best show the new ideas. Use code from the repo, not invented examples.
3. Create the page with the Notion MCP `create-pages` tool under the parent, with these sections:
   - Callout with the goal and the time needed (reading + exercises).
   - **Что сделали и зачем**: two or three sentences, link to the PR and the Linear issue.
   - **Элементы языка и приёмы**: one subsection per topic, each with a snippet from the PR and an explanation of why it is written this way. Say what the compiler or the runtime does under the hood (DI container, async state machine, GC, JIT) when it matters: interviewers ask about it.
   - **Как это в TypeScript/Node.js**: a table "TypeScript/Node.js | C#/.NET | Ключевая разница", then prose for the subtle points (value vs reference types, `Task` vs `Promise`, nominal vs structural typing, threads vs the event loop).
   - **Типичные ошибки**: what a TypeScript developer is likely to get wrong, and which analyzer, compiler warning or test catches it.
   - **Упражнения**: 3–6 checkboxes, small and runnable in this repo, at least one that modifies real code and runs `make check`.
   - **Ссылки**: official docs first (learn.microsoft.com), then one good article or book chapter.
4. Add a link to the new page in the "Страницы" section of the parent page.
5. Add the page link to the PR description and to the Linear issue.

## Quality bar

- Explain "why", not just "what". Prefer one precise comparison over three vague ones.
- Every code block is valid C# from the repo or clearly marked as a sketch.

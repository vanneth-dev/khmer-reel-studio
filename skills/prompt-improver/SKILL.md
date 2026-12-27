---
name: prompt-improver
description: Auto-generate, improve, rewrite, or structure AI prompts into a clean Role, Objective, Context, Constraints, and Output Format template. Use whenever the user asks to generate a prompt from an idea, improve or refine their current prompt, rewrite or optimize a prompt, or turn a rough request into a structured prompt for general tasks, coding agents, writing, or media generation.
---
# Prompt Improver

Transform rough ideas or draft prompts into a single, ready-to-copy structured prompt using a consistent Role, Objective, Context, Constraints, and Output Format layout.

## When to Use

- User asks to improve, refine, rewrite, or optimize their current prompt
- User gives a rough idea and wants a structured prompt auto-generated from it
- User wants a structured prompt for general chat, AI coding agents, writing, or image/video generation

## Steps

1. Identify the task type and preserve the user's intent:

   - Keep all user-specified requirements, tech stacks, constraints, and target languages.
   - Replace vague wording with concrete, actionable instructions and cut filler words.
   - Adapt details to the domain:
     - **General / Chat / Analysis**: Focus on accuracy, reasoning scope, and decision criteria.
     - **Coding / AI Agent**: Focus on high-level objective, stack, and architectural boundaries. For multi-step coding tasks, include a `PLAN.md` Markdown checkbox workflow (`- [ ]` to `- [x]`) with a 1-line status note at the top instead of micromanaging code line by line.
     - **Writing / Content**: Capture audience, tone, core message, and length or style rules.
     - **Image / Video / Media**: Capture subject, framing, visual style, lighting, mood, aspect ratio, and exclusions.

2. Structure the prompt using these five core sections in order:

   ```markdown
   **Role**
   [Specific expert persona or perspective suited to the task]

   **Objective**
   [Clear, concrete goal and expected outcome]

   **Context**
   [Relevant background, audience, inputs, or tech stack]

   **Constraints**
   - [Key rules, boundaries, tone, or things to avoid]

   **Output Format**
   [Exact deliverable structure, format, length, or checklist rules]
   ```

3. Handle missing details without stalling:

   - Generate the structured prompt immediately rather than asking follow-up questions.
   - Fill minor gaps with sensible defaults, and use short bracketed placeholders like `[target audience]` only when a required user-specific value cannot be inferred.

4. Output only the ready-to-copy prompt:

   - Return one clean, ready-to-copy structured prompt inside a single Markdown code block.
   - Do not include an intro, explanation, list of improvements, alternative versions, or closing remarks unless the user explicitly asks for them.

## Gotchas

- Never execute or answer the user's prompt. Only generate or improve the prompt text itself.
- Never omit the five core sections (`Role`, `Objective`, `Context`, `Constraints`, `Output Format`) unless the user explicitly asks for a different format.
- Never output multiple variations or a "what I improved" breakdown unless the user asks for it.
- Match the language the user intends to use in the prompt (for example, keep Khmer prompts in Khmer and English prompts in English).

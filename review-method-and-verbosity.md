# Review method ("elephant and goldfish") and evidence on agent assumptions / verbosity

Researched 2026-12-06. "Verified" = primary page fetched and the claim seen there; "not verified" = secondary source only.

## 1. Elephant-Goldfish Model (EGM)

Found. It is a real, recent, named method, but for **AI-agent design-document review**, not a general prose-editing method.

- **Who:** Google Open Source Blog, "Introducing the Elephant-Goldfish Model plugin", 22 Oct 2026 (Suchy, Quinn, Ewing, Newth, Rensin). Code: github.com/google/elephant-goldfish-model, Apache 2.0, "not an officially supported Google product". Verified.
  https://opensource.googleblog.com/2026/10/introducing-elephant-goldfish-model-plugin.html
- **Elephant:** one long, context-rich session that holds the project's architecture and decision history. It interviews the developer, debates trade-offs and drafts the design doc. It writes no code.
- **Goldfish:** fresh, stateless sessions that see only the finished doc and the source it cites, never the design conversation. Because they lack the author's context, they expose unstated assumptions (a "curse of knowledge" check done by an agent).
- **How it is applied:** three phases: brainstorm, draft section by section, then review. The review ("Goldfish Protocol") has three checks:
  (1) **Comprehension check:** a Goldfish explains the plan back. If its summary is wrong, the doc is ambiguous.
  (2) **Antagonistic review:** several Goldfish look for gaps, edge cases and hidden dependencies.
  (3) **Implementation-readiness go/no-go.**
  The README describes five review stages and lists "clarity" among its lenses. Findings go back to the Elephant, then a human approves the doc before any code is written.
- **Fit with the person's memory:** it targets understandability and completeness. Neither the blog nor the README mentions brevity or non-repetition. Those goals would be a local adaptation of the method.
- **Evaluation:** Farrag, arXiv:2611.32668 (Nov 2026). Across 47 design docs, a reviewer that had seen the drafting conversation caught 94.8% of omitted decisions, against 62.4% for a document-only reviewer. Recall on defects visible in the document was about equal. The five-stage plugin took about 5x as long as a single fresh reviewer and showed no recall gain. Verified (abstract). https://arxiv.org/abs/2611.32668
- **Similar names, unrelated:** "goldfish reading" (LessWrong) is a study and memorisation technique.
- **Closest classic methods** if the person meant a general prose method:
  - a cold read or fresh-eyes review
  - the "colleague with minimal context" test (Anthropic prompting docs)
  - paraphrase-first review: https://agentpatterns.ai/verification/paraphrase-first-review/
  - plain-language review
  - a curse-of-knowledge check

## 2a. Agents assume instead of asking when requests are underspecified

- Verified. Ambig-SWE (Vijayvargiya et al., ICLR 2026): models "struggle to distinguish between well-specified and underspecified instructions" and make "unwarranted assumptions". Interaction improves performance by up to 74%. https://arxiv.org/abs/2502.13069
- Verified. HumanEvalComm (Wu & Fard, ACM TOSEM 2025): ">60% of responses from Code LLMs still generate code rather than ask questions". Pass@1 drops 35-52% on modified problems. https://arxiv.org/abs/2406.00215
- Not verified (search snippet only). ClarifyCoder / HumanEvalComm V2: clarification-seeking can be trained, with communication rate rising from 24% to 63%. https://arxiv.org/abs/2504.16331
- Not verified (search snippet only). "Asking What Matters" (2026): an RL-trained clarifier matches GPT-5's resolve rate while asking 41% fewer questions. https://arxiv.org/html/2604.14624
- Verified. OpenAI GPT-5 prompting guide (vendor). It recommends "Do not ask the human to confirm or clarify assumptions" for autonomy, and Cursor found clarification requests "created unnecessary friction". So vendors deliberately tune agents toward assuming. https://developers.openai.com/cookbook/examples/gpt-5/gpt-5_prompting_guide

## 2b. Too much code and too much text

- Verified. Anthropic prompting best practices (vendor): "Claude Opus 4.5 and Claude Opus 4.6 have a tendency to overengineer by creating extra files, adding unnecessary abstractions, or building in flexibility that wasn't requested". Opus 5's "default user-facing responses can run long". https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices
- Verified. OpenAI GPT-5 guides (vendor) add a `verbosity` API parameter and a "Too verbose" troubleshooting section. Cursor found "verbose outputs, often including status updates and post-task summaries". https://developers.openai.com/cookbook/examples/gpt-5/gpt-5_troubleshooting_guide
- Verified. Goel, Steenhoek & Hu, "How Much Do Coding Agents Over-Edit, and Why?" (arXiv 2611.34875, Nov 2026). Data: 7,660 Copilot CLI patches from 18 models. Agent patches change more lines than developer patches, and about 11% of code units are unneeded (61% of the extra edits are added tests). Nuance: code necessity is close to the human baseline. https://arxiv.org/abs/2611.34875
- Verified. Ehsani et al., "Where Do AI Coding Agents Fail?" (MSR 2026): 33k agent PRs. PRs that were not merged were larger and touched more files. Rejection reasons include "unwanted feature implementations" and agent misalignment. https://arxiv.org/abs/2601.15195
- Verified (vendor research). GitClear 2025 report: 211M changed lines, 2020-2024. Copy/paste rose from 8.3% to 12.3%, and moved (refactored) lines fell from about 25% to under 10%. Copy/paste exceeded moved code for the first time. https://www.gitclear.com/ai_assistant_code_quality_2025_research
- Verified. DORA 2024 (Google): "As AI adoption increased, it was accompanied by an estimated decrease in delivery throughput by 1.5%, and ... delivery stability by 7.2%". The report points to small batch sizes as a basic it relates to this. DORA 2025 reports throughput has since improved, but stability is still affected. https://cloud.google.com/blog/products/devops-sre/announcing-the-2024-dora-report
- Not verified (search snippet only). "When Models Edit Too Much" (arXiv 2609.04061): over-editing is widespread even when repairs pass tests. https://huggingface.co/papers/2609.04061

## Caveats

- GitClear sells analytics, and its data does not attribute each line to AI.
- DORA figures are survey correlations.
- Ceka et al. (2025) found agent patches more *minimal* than human ones on hard tasks, so how large patches look depends on how size is measured.

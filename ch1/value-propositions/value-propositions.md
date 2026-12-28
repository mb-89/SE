# Chapter 1 · 1.5 Value propositions

## Guidance

Need: the method is re-explained in every session, and an engineer without training in systematic engineering does not know it.

SE: guidance loads with the agent and biases it to SE's tools and process. By default, a task is walked through the full process; the person can override that. The same guidance teaches the engineer the method while they work.

Measure: corrections we have to make twice in one session (none: a correction holds for the rest of the session), and steps skipped without the person's word. For the engineer: steps they do alone after the agent showed them once.

## Guardrails

Need: without checks, the agent skips the tools and the output loses its shape.

SE: guidance does most of the steering; walls are few. QA where work is merged and released, as much as needed and as little as possible: lenient while working, strict at release. You can switch any of it off, visibly and only on your request.

Measure: improper work that is merged or reaches a release (none at release).

## Tools

Need: the agent spends its reasoning on boilerplate, and the engineer does routine steps by hand.

SE: frequent work becomes a fast, deterministic tool, for the agent and for the engineer.

Measure: tokens and time spent on boilerplate (less is better). A tool that is slower than the agent doing the same work by hand, at the same quality, has failed.

## Lean output

Need: agents overbuild: code nobody asked for, padded prose.

SE: output carries only what a requirement needs; what no requirement needs is found, and can go.

Measure: code that no requirement needs, and padding in prose (less is better).

## Efficiency

Need: rules, tools and guidance usually make an agent costlier, and a plain agent needs many corrections before it meets what the person wants.

SE: the agent meets the person's requirements with fewer corrections, at a lower cost for the same quality.

Measure: cost (tokens) against quality over a build and a few changes, against a plain agent. Quality is the errors left and the correction rounds. A correction round is one time the person sends delivered work back. The person's answers to questions count as effort too. Time counts with a low weight: a longer run is fine when the tokens do not grow and the result is better.

## Modularity

Need: one SE for everyone loads what nobody needs, and private guidance and tools must stay private.

SE: everything comes as components. You choose and order them for your machine and project, and add your own without touching anyone else's.

Measure: changes that span components, and loaded parts the work does not use (less is better).

## Without an agent

Need: engineering support must not stop when there are no tokens or no agent, and colleagues without SE must take part.

SE: every command works from a CLI. Templates render to standalone HTML that a person fills in, sends by email and returns; SE takes the answers back into the work.

Measure: steps a person cannot do without an agent (fewer is better).

## Proposed, not decided

### Quality

Need: a tool that guides and checks the work of others must hold its own work to a standard.

SE: we judge ourselves against high quality standards, and we trace and test against them.

Measure: at each release, every quality requirement has a check that passed.

An agent wrote this eighth value in commit 280ab2b08, which says "Proposal, not blessed by the owner". That commit gives the sentence after "SE:" as the owner's words of 22 December; the need and the measure are the agent's.

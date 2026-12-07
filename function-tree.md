# Prior art check: step 4.1 function tree (and process-step modelling)

Research date: 2026-12-07. Legend: **[V]** checked against the primary source or its official page, **[S]** secondary sources only, **[U]** from memory or not checked, so check before citing.

Question: functions often map one-to-one to the functional requirements. Then why have them?

Short answer: a requirement says what a stakeholder **gets**. A function says what the system **does to a flow**. The two lists differ only when the functions carry flows, internal (enabling) functions, or a regrouping across requirements. A function tree without flows gives little beyond the requirements list.

## 1. What each method says functions are for

| Source | Artefact | What functions give that requirements do not |
|---|---|---|
| Pahl & Beitz, *Engineering Design* | Overall function, split into sub-functions, joined by flows of material, energy and signal (a **function structure**) | Solution-neutral units of lower complexity. You search solution principles per sub-function and combine them (morphological box). The structure is "the central working artefact" of conceptual design. [S] [Cambridge review](https://www.cambridge.org/core/product/07F82713D5DB9398B802CDA798BA6A31/core-reader) |
| VDI 2221-1:2019 (and old VDI 2222) | Function structure, then solution principles, then morphological combination, then modules | The same chain: functions are the rows for the solution search and the basis for modules. [S] [VDI 2221 pattern](https://commons-os.github.io/patterns/vdi-2221-systematic-approach-to-design/), [VDI TOC](https://m.vdi.de/fileadmin/pages/vdi_de/redakteure/richtlinien/inhaltsverzeichnisse/3091310.pdf) |
| INCOSE SE Handbook (functional analysis and allocation; v3 App. J; v4/v5 architecture definition) | Functional architecture: functions, sub-functions, I/O flows; requirements allocated to functions; functions allocated to elements | Finds **derived** functional, performance and **interface** requirements. Function = "a characteristic task, action, or activity that must be performed to achieve a desired outcome". [S] [Wikipedia FA&A](https://en.wikipedia.org/wiki/Functional_analysis_and_allocation), [INCOSE IS2010](https://www.incose.org/wp-content/uploads/legacy/presentation/IS2010-pdf/4-4-2.pdf) |
| SEBoK, Logical / Functional Architecture | Functions that transform input flow items into output flow items (data, material, energy) | Notes that "a static functional hierarchy does not represent well how the flows of inputs and outputs are exchanged". So the hierarchy alone is not enough. [V] [Logical Architecture](https://sebokwiki.org/wiki/Logical_Architecture), [Functional Architecture](https://sebokwiki.org/wiki/Functional_Architecture) |
| NASA SE Handbook SP-2016-6105, §4.3 Logical Decomposition | Logical decomposition models (functional, behavioural, data flow, N2, FFBD) | Creates the **detailed functional requirements** and links functions, trade studies and **interface characteristics** to requirements. Functions are sequenced so that each operational use can be traced end to end. [V] [NASA §4.3](https://www.nasa.gov/seh/4-3-logical-decomposition) |
| FFBD (NASA, DoD) | Functions in time order, with AND/OR gates | Sequence and concurrency. Not data. Pair with an N2 chart for data. [S] [SEBoK](https://sebokwiki.org/wiki/Logical_Architecture) |
| IDEF0 (FIPS 183, IEEE 1320.1) | Boxes with ICOM arrows; a node tree plus decomposition diagrams | Each function shows Input, Control, Output, Mechanism. The arrows, not the boxes, carry most of the information. [V] [FIPS 183](https://nvlpubs.nist.gov/nistpubs/Legacy/FIPS/fipspub183.pdf) |
| SysML / OOSEM / Arcadia-Capella | Activities (functions) with object flows; allocation to blocks / components | Capella rule: a functional exchange between two functions on **two different components** is allocated to a component exchange; exchange items on the interface are **derived** from the functional exchanges. This is exactly SE chapter 5's "interface owed where a flow crosses two elements". [S] [Capella forum](https://forum.mbse-capella.org/t/functional-exchanges-mapped-in-component-exchanges/5958), [Capella/SysML paper](https://mirror.umd.edu/eclipse/capella/publis/INCOSE_Capella_SysML_paper.pdf) |
| Axiomatic design (Suh) | FR–DP hierarchy built by **zigzagging**: decompose FR, choose DP, then decompose FR again under that DP | FRs are "a minimum set of independent requirements". You **cannot** decompose functions far without first choosing a solution. The design matrix tests independence (uncoupled > decoupled > coupled). [S] [MIT axiom intro](https://web.mit.edu/axiom/www/introduction.shtml), [Wikipedia](https://www.wikipedia.org/wiki/Axiomatic_design) |
| Functional basis (Stone, Wood, Hirtz et al. 2002) | Verb + flow vocabulary (about 15 function classes; flows = material, energy, signal) | A controlled vocabulary makes function models comparable and searchable. [V] [NIST](https://www.nist.gov/publications/functional-basis-engineering-design-reconciling-and-evolving-previous-efforts) |
| Module heuristics (Stone, Wood, Crawford 2000, *Design Studies* 21(1)) | Modules from the function structure: dominant flow, branching flow, conversion–transmission | Modules come from **flows**, not from the tree. [S] [Scholars' Mine](https://scholarsmine.mst.edu/mec_aereng_facwork/5497) |

Common thread: every method that gets real value from functions uses their **flows** (to find interfaces, modules, derived requirements). The hierarchy is mainly an index.

## 2. Function tree vs function structure

| | Function tree (hierarchy) | Function structure (network) |
|---|---|---|
| Content | Parent–child (fn-a.b under fn-a) | Functions plus typed flows (material/energy/signal; for software: data, control, events) |
| Answers | "What is part of what?" Scope, completeness at one level | "What passes from where to where?" |
| Feeds the morphological box | **Yes**: one tree level (or a cut through the tree) gives the rows | Partly: flows between rows give **compatibility constraints** between cells (option A1 outputs JSON, B2 needs a DB row) |
| Feeds interfaces | No: the tree has no edges between siblings | **Yes**: allocate functions to elements; each flow that crosses two elements is an interface (Capella rule, N2 chart, function DSM) |
| Feeds clustering | Weak (clusters = subtrees, which is the arbitrary part) | Strong: function DSM / flow heuristics cluster by interaction |

So: the **tree** (or a flat list) feeds 4.4, the **structure** feeds chapter 5. A tree with no flows gives chapter 5 nothing.

Note on the morphological box: its rows must be roughly independent (Zwicky; Suh's independence axiom). Rows taken from flows that are tightly coupled give many inconsistent lines. Clustering by flows (function DSM) before 4.4 makes rows more independent. [U for Zwicky detail]

## 3. How to model a function properly

**Standard notation (Pahl & Beitz; functional basis):**

- A function is a **transformation**: an intended relation between input flows and output flows. It converts a flow from an input state to an output state. [S] [Cambridge review](https://www.cambridge.org/core/product/07F82713D5DB9398B802CDA798BA6A31/core-reader)
- Name: verb + flow object ("change signal", "store liquid"). The functional basis gives a fixed verb set (branch, channel, connect, convert, provision, signal, control magnitude, support) and a fixed flow set. [S] [NIST](https://www.nist.gov/publications/functional-basis-engineering-design-reconciling-and-evolving-previous-efforts), [verb list U]
- Drawing: box with input flows entering left, output flows leaving right. Pahl & Beitz draw material, energy and signal with different line styles. IDEF0 adds controls (top) and mechanisms (bottom), which are **not** transformed. [U on line styles] [V] [FIPS 183](https://nvlpubs.nist.gov/nistpubs/Legacy/FIPS/fipspub183.pdf)
- Start with the **overall function** as a black box: all flows that cross the system boundary. Then open the box into sub-functions.
- **Joining:** an output flow of one function becomes the input flow of another. The joined network is the function structure. Flows that leave the structure go to an actor or a store.
- **Rule of change:** the output must differ from the input in form, content, place, time (storage) or quantity (branch, combine). A pass-through is not a function.

**Flow types for a software/agent tool like SE:**

| Pahl & Beitz | SE equivalent | Examples | Model as |
|---|---|---|---|
| Material (conserved, has identity) | **Artefact**: a persistent, versioned document or file | need statement, requirement set, candidate table, ADR, code, test | flow (A) |
| Signal (carries information, transient) | **Information / signal**: message, event, verdict, decision | "gate passed", validator findings, a person's answer, trigger "requirement changed" | flow (S) |
| Energy (drives the conversion) | **Effort**: agent tokens, compute, human attention | review time, context budget | usually a mechanism (resource), not a flow; model it only if a quality requirement constrains it |
| (state) | **Store**: an artefact at rest between steps | the `spec/` tree, trace index | a store node (DFD data store), written by one function and read by another |
| (not a flow) | **Control** | templates, EARS grammar, ISO 25010, gate criteria | IDEF0 control |

Data vs state: data in motion is a flow; state is a store. Keep the two apart, because interfaces in chapter 5 come from flows **and** from shared stores (two elements that write or read the same store also owe an interface).

**Worked example 1: SE step "derive interfaces" (chapter 5)**

```
[A] function structure ──┐
[A] allocation fn→element ┤→ Derive interfaces ──→ [A] interface list ──→ ch. 6 design
                          │   (control: rule "flow crosses two elements")
                          └                     ──→ [S] unallocated-flow warning ──→ person
Sub-structure (opens the box):
  Find crossing flows:  structure + allocation → [A] crossing-flow list
  Group by element pair: crossing-flow list    → [A] interface candidates
  Name and type:        candidates             → [A] interface list
                                               → [S] warning (flow with no element)
```

The parent's external flows (2 in, 2 out) equal the external flows of the sub-structure. This is the balancing rule.

**Worked example 2: SE step "write requirements" (chapter 3)**

```
[A] need statement ───┐
[S] person's answers ─┤→ Formulate requirement → [A] requirement draft ─→ Check requirement → [A] requirement set (store)
                      │   (control: EARS template)                     (control: ISO 25010, smell rules)
                      └                         → [S] open question → person      → [S] findings → Formulate requirement (loop)
```

"Check requirement" changes an artefact into a verdict signal. "Formulate requirement" changes a need (prose) into a requirement (structured). Both pass the rule of change.

**How the tree relates:** the tree is **not** a second model. It is the nesting of the structure: each parent is the black box of its child structure (fn-a = black box; fn-a.1 … fn-a.n = its opened content). Two rules make the nesting sound:

- **Balancing:** the child structure has the same external flows as the parent (DFD balancing; IDEF0 boundary arrows). [S] [DFD rules](https://allannait.github.io/anap1525/dfd/rules.html)
- **Derive the tree from the structure:** group functions that exchange many flows into one parent (cluster by flows). A tree drawn first, without flows, groups by name only.

## 3b. Flow types and matching

The person's point: when you join two functions, the output of one must match the input of the next. It must have the same kind, the same type and the same unit. Physics checks units. Code checks types. Each method below checks some part of this.

| Method | What gives a flow its type | Rule at a join | Rule between levels |
|---|---|---|---|
| **Functional basis** (Hirtz et al. 2002) | 3 classes, then sub-classes: material (human, gas, liquid, solid, plasma, mixture), signal (**status**: auditory … visual; **control**: analog, discrete), energy (13 kinds). Energy can add power conjugates (effort, flow), for example "human force", "torque". | None in the paper. Typing is a shared vocabulary, so two models use the same words. The words "conserve" and "balance" do not occur. [V] [NIST PDF](https://tsapps.nist.gov/publication/get_pdf.cfm?pub_id=821676) | None stated. |
| **Stone & Wood 2000** (derivation method) | Same flow set | "Become the flow": follow each input flow from entry to exit; if it is converted, follow the new flow until it exits. Chains join where flows meet. This is an informal tracking rule, not a check. [V] [JMD 122(4) PDF](https://wiki.opensourceecology.org/images/7/7a/Stone_Wood_Development_of_a_Functional_Basis_for_Design.pdf) | Black box flows = flows of the aggregated model. |
| **Sen, Summers, Mocko 2011** (*J. Eng. Design* 22) | Formal verb definitions (Branch, Distribute, Convert_Energy) | Two checks: **topological** consistency and **conservational** consistency (mass and energy in = out, plus losses). Algorithms run them on early function models. [S] [abstract](https://bvbvf1.bib-bvb.de/vufind/PrimoRecord/cdi_proquest_journals_905089605) | — |
| **Pahl & Beitz** | Material, energy, signal; different line styles | Conservation of energy and material holds for each function; at combination, check that the flows of neighbouring solution principles fit (a consistency matrix). [U] Motte and Bjärnemo call their compatibility matrix the inverse of the P&B consistency matrix. [S] [DS paper](https://designsociety.org/download-publication/29418/COMPATIBILITY+MATRIX+METHODOLOGY+APPLIED+TO+THE+IDENTIFICATION+OF+VEHICLE+ARCHITECTURES+AND+DESIGN+REQUIREMENTS) | — |
| **SysML v1.6** | Flow property (direction in/out/inout, typed by block, signal or value type); item flow (conveyed classifier); value type with **quantityKind** and **unit** (QUDV, after VIM3) | Flow properties match when directions match and the **target type is the same as, or a generalization of, the source type** (§9.3.2.8). Conveyed items must be compatible with the flow properties at **both** ends (§9.3.2.12). A conjugated interface block (~IB) swaps in and out (§9.3.2.15). [V] [SysML 1.6](https://www.omg.org/spec/SysML/1.6/PDF) | Between views, not levels: item flows can be allocated from activity object nodes to connectors (§9.1, Clause 15). |
| **SysML v2.0** | Port definitions with directed features; items; attributes typed by ISQ quantities | Two features match when their definitions conform and their directions are conjugate. Two ports conform when each feature has a match. A conjugated port (~P) conforms by construction (§7.12). The quantities library (ISQ and SI from ISO/IEC 80000) supports "static type and quantity dimension analysis" (§9.8.1). [V] [SysML 2.0](https://www.omg.org/spec/SysML/2.0/Language/PDF) I found no validation constraint in the spec that rejects a flow whose payload types do not conform. Tools must add that check. [V, my reading] | — |
| **Capella / Arcadia** | Exchange item (kind: FLOW, OPERATION, EVENT, SHARED_DATA) made of elements typed by data types, which include **PhysicalQuantity** with a **Unit** [V] [metamodel](https://github.com/eclipse-capella/capella/blob/master/core/plugins/org.polarsys.capella.core.data.gen/model/Information.ecore) | DCOM_13: warn if a functional exchange carries items not on its source or target port. DCOM_22: port and its exchanges must have **exactly the same** items. DCOM_21: warn on unused port items. [V] [rules](https://github.com/eclipse-capella/capella/blob/master/doc/plugins/org.polarsys.capella.validation.doc/html/Validation%20Rules/design/completeness/ValidationRules.mediawiki) | DCOM_15–17: items on a component interface = items on the ports of its allocated functions. Component exchanges get their items from the allocated functional exchanges. [V] same link; [S] [forum](https://forum.mbse-capella.org/t/exchanged-item-in-in-out-ports-functional-exchanged-and-component-exchanged/3144) |
| **IDEF0** | Arrow label (noun phrase) plus glossary; no types | Branches may unbundle, joins may bundle meanings. | Each boundary arrow on a child diagram "shall correspond" to an arrow on the parent box; ICOM codes (I1, C3 …) give the match. The role may change (a parent control can be a child input). [V] [FIPS 183 §3.3.2.7–8](https://nvlpubs.nist.gov/nistpubs/Legacy/FIPS/fipspub183.pdf) |
| **DFD + data dictionary** (DeMarco, Yourdon) | Dictionary entry per flow: composition with = (is made of), + (and), [ \| ] (one of), { } (repeat), ( ) (optional) [U on notation] | Same flow name on both ends | **Balancing:** child flows equal parent flows, or are parts of them by the dictionary (a parent flow may split into its components). [S] [Fresno handout](https://zimmer.csufresno.edu/~sasanr/Teaching-Material/SAD/Data-Flow-Diagramming/DFD%20Handout.pdf) |

**Two lessons.** (1) The mechanical check is always **structural**: same item, compatible type, matching direction, same items on both ends and on the parent. (2) Conservation is a **physics** rule. It applies to material and energy. It does not apply to signals, which you can copy and drop.

**Software analogies.**

- **Typed interfaces, Liskov, design by contract:** a join is safe when the producer's guarantee (postcondition, output type) implies the consumer's need (precondition, input type). This is SysML's "target type same or more general". [U] Meyer, *OOSC* 2nd ed.
- **Schema compatibility:** Confluent Schema Registry checks each new schema against old ones: BACKWARD (new reader reads old data; the default), FORWARD, FULL, and *_TRANSITIVE variants, for Avro, Protobuf and JSON Schema. [V] [Confluent](https://docs.confluent.io/platform/current/schema-registry/fundamentals/schema-evolution.html) Protobuf: never change or reuse a field number; reserve removed ones; only some type changes are wire-compatible. [V] [protobuf.dev](https://protobuf.dev/programming-guides/proto3/)
- **Units as types:** F# checks units of measure at compile time; only values with the same unit add. [V] [F# docs](https://learn.microsoft.com/en-us/dotnet/fsharp/language-reference/units-of-measure) GNAT Ada uses the `Dimension_System` aspect (up to 7 base dimensions) for compile-time dimension checks. [V] [GNAT](https://gcc.gnu.org/onlinedocs/gnat_ugn/Performing-Dimensionality-Analysis-in-GNAT.html) Kennedy cites Mars Climate Orbiter (1999): a metric/imperial unit mismatch at an interface. [S] [Kennedy blog](https://learn.microsoft.com/en-us/archive/blogs/andrewkennedy/units-of-measure-in-f-part-one-introducing-units)

**Link to the morphological box (4.4).** Ritchey's Cross-Consistency Assessment (CCA) judges each **pair** of values from two parameters: can they coexist? There are three types of constraint: **formal** (logical contradiction), **empirical** (judged impossible or very improbable), **normative** (ruled out by ethics, policy; label them, and judge them last). Zwicky used only yes/no. [V] [Ritchey 2015, AMG 4(2)](https://www.swemorph.com/pdf/amg-4-2-2015.pdf), [Ritchey GMA](https://www.swemorph.com/pdf/gma.pdf) First, CCA asks whether two parameters are **directly connected**. If not, skip the pair. A spurious direct link over-constrains the model and removes valid solutions. [V] same

Ritchey does **not** use interfaces or flows as the basis for judgments. Judgments come from experts in a workshop, and his examples are policy models. A 2026 paper on selecting principles (Haddad and Seibel, DESIGN 2026) also takes cross-principle incompatibility as given input; it does not derive it from flows. [V] [Cambridge](https://www.cambridge.org/core/product/D32EF25172B762F9ED07C2BBFEC40DE0/core-reader) I found no method that derives CCA pairs from flow types. This part seems to be SE's own. It fits Ritchey well:

- Two rows (function clusters) are **directly connected** if and only if a flow joins them. Other row pairs: no assessment.
- For a connected pair, option a (row X) and option b (row Y) are a **formal** inconsistency if the type that a produces for flow f does not match the type that b accepts. Mark it X. Or keep it, and add an adapter function (a new enabling function; feed it back to chapter 3).
- Empirical and normative pairs stay human judgments. Label each mark with its type.

**Proposal for SE: the flow record.**

| Field | Content | Example |
|---|---|---|
| id, name | Noun phrase | `fl-req-set`, "requirement set" |
| kind | **A** (artefact), **S** (signal), **store**, or **control** | A |
| type | Format and schema or template ref, with version | Markdown, template `req-set` v1; or JSON Schema `$id` |
| unit, quantity kind | Only for numeric content | tokens, seconds, count |
| producer | Function id or actor (one) | `fn-b.2` |
| consumers | Function ids, actors or stores (one or more) | `fn-c.1`, person |
| part of | Parent flow, for balancing (dictionary "=") | `fl-spec` |

Option cells in 4.4 add, per boundary flow of their row: the type they produce or accept.

**Mechanical checks that follow:**

1. **No untyped flow:** every flow has kind and type; numeric content has a unit.
2. **Type match at each join:** same kind; the consumer accepts the producer's type (same or more general; schema change at least BACKWARD-compatible); same unit and quantity kind, or an explicit convert function.
3. **Kind rules:** a control is read, not transformed. An artefact (A) is not lost: each A input appears, changed, in an output or a store (weak conservation, after Stone & Wood). Signals are exempt.
4. **Balancing between levels:** the child's boundary flows equal the parent's flows, or are declared parts of them (IDEF0 ICOM, DFD dictionary).
5. **Interface derivation:** a flow that crosses two elements gives an interface with the same types (Capella DCOM_15–17).
6. **Cross-consistency pairs for the box:** connected row pairs come from flows; formal X marks come from check 2 on option types. The person judges only the rest.

## 4. Criticism: when functional decomposition is redundant or harmful

- **Parnas 1972**: decomposing by processing steps (a flowchart) gives worse modules than decomposing by **design decisions likely to change** (information hiding). The criticism is about **modules**, not about function analysis as such. [V] [Parnas PDF](https://www.cse.sc.edu/~mgv/csce590f20/ParnasCriteria.pdf), DOI 10.1145/361598.361623
- **Bass, Clements, Kazman** (*Software Architecture in Practice*, §3.1 / ch. 4): functionality is largely orthogonal to structure. If functionality were the only concern, "a single monolithic blob" would do. **Quality attributes drive structure.** [S] [UTD slides](https://personal.utdallas.edu/~mcp130030/talks/t20190520arch.pdf)
- **Löwy, *Righting Software***: functional decomposition is a root cause of poor maintainability, because one requirement change touches many components. Use volatility-based decomposition instead. [S] [InfoQ review](https://www.infoq.com/articles/book-review-righting-software), [InformIT excerpt](https://www.informit.com/articles/article.aspx?p=2995357&seqNum=2)
- **Meyer, *Object-Oriented Software Construction***: "real systems have no top"; top-down functional decomposition fixes the main function too early. [U]
- **MBSE practice**: Rosenberg and Moberley (*Pain-Free MBSE*) name "functional decomposition slows everything down" as a pain point. An INCOSE 2010 talk warns that methods "force" early specification of objects. Counterpoint: Arcadia keeps a functional dependency graph as essential to architecture. [S] [Leanpub](https://leanpub.com/pain-free-mbse), [INCOSE 2010](https://www.incose.org/wp-content/uploads/legacy/presentation/IS2010-pdf/5-5-2.pdf)
- **Axiomatic design (implicit critique of pure trees)**: a deep function tree that does not zigzag with solutions is not well-founded, because lower functions depend on the chosen solution. [S] see §1

What practitioners do instead (software):

| Practice | Unit of "what" | Note |
|---|---|---|
| Attribute-Driven Design 3.0 (SEI; Cervantes and Kazman 2016) | Drivers: design purpose, quality attribute scenarios, **primary functionality**, architectural concerns | Functionality is one driver, used as a check, not the decomposition basis. [V] [SEI ADD 3.0](https://sei.cmu.edu/library/add-30-rethinking-drivers-and-decisions-in-the-design-process/) |
| Use-case-driven architecture (Jacobson; OOSEM) | Use cases, realised by collaborations of elements | Use cases are close to SE's "ability to <verb> <object>" requirements. [U] |
| User story mapping (Patton) | Backbone of user activities, then tasks, then stories | A two-level function tree from the user view. [U] |
| Capability maps (TOGAF, DoDAF) | Capabilities: stable "what" of a business, no "how" | Same role as top-level functions. [U] |
| Volatility-based / domain decomposition (Löwy; DDD) | Areas of change; bounded contexts | Ignores functions for structure. [S] |
| Cluster requirements directly | Requirement DSM or affinity grouping | Works when requirements already are function-like. [U] |

Key point for SE: the critique hits **"function = module"**. SE avoids this if chapter 5 picks elements from options and quality requirements, and only **allocates** functions to them (many-to-one, one-to-many allowed). Functions then serve allocation and interface derivation, not structure.

## 5. Test: does the step pay its way?

Functions add information beyond the requirements only through these channels:

| # | Channel | Evidence that it pays | Prior art |
|---|---|---|---|
| C1 | **Flows** | Functions pass data/artefacts to each other; at least two candidate elements exist | INCOSE FA&A, NASA §4.3, Capella, IDEF0 |
| C2 | **Enabling functions** | Functions with no stakeholder requirement (store, parse, validate, index) appear, and they become derived requirements | INCOSE "derived requirements", NASA §4.3 |
| C3 | **Regrouping** | Many-to-many trace: one requirement needs several functions, or one function serves several requirements | Pahl & Beitz; Suh (minimum independent FR set) |
| C4 | **Gap finding** | Flow closure finds an input with no producer, or an output with no consumer | DFD "miracle", "black hole", "grey hole" rules [S] [DFD rules](https://allannait.github.io/anap1525/dfd/rules.html); Twin Peaks |
| C5 | **Option search** | Options found per function differ from options per requirement (solution-neutral wording opens the search) | VDI 2221, morphological box |

Twin Peaks (Nuseibeh 2001): requirements and architecture are developed **in parallel and iteratively**; work on the solution exposes missing or wrong requirements. C2 and C4 are where this happens in step 4.1. [V abstract] [Open University](https://oro.open.ac.uk/2213), DOI 10.1109/2.910904

**Proposed test (run after a cheap first pass of 4.1):**

1. Write functions as verb + object, each with input and output flows.
2. Count:
   - `R` = functions that trace to exactly one requirement and that requirement to exactly one function (pure renames);
   - `E` = enabling functions (no direct requirement);
   - `X` = flows between functions;
   - `G` = gaps found by flow closure (new or changed requirements).
3. **Keep** the step if any is true: `E ≥ 1`, `G ≥ 1`, `X ≥ 1` with two or more likely elements, or pure renames `R` are under about half of the functions.
4. **Skip** (use the requirements as rows directly) if all are true: most functions are renames, `E = 0`, `G = 0`, and the system is likely one element (a single script or skill). Then the morphological box rows are the functional requirements or, better, the open design decisions (see ADD).
5. Feed gaps back to chapter 3 (Twin Peaks), with a trace "found in 4.1".

When to skip, short: small tool, one element, no internal data hand-offs, requirements already solution-neutral and non-overlapping. When it pays: SE itself (many artefacts handed between steps: vision → requirements → candidates → elements → tests), plugins with hooks, validators and templates.

## 6. Modelling one process step (SIPOC and its relatives)

Established variants:

| Model | Fields | Source |
|---|---|---|
| SIPOC / COPIS (Six Sigma) | Suppliers, Inputs, Process, Outputs, Customers. COPIS fills it from the customer backwards. | [S] [Wikipedia](https://en.wikipedia.org/wiki/SIPOC), [iSixSigma](https://isixsigma.com/category/sipoc-copis) |
| SIPOC with controls and resources ("SIPOC-R" label is rare) | Adds controls (when to start/stop, how to measure) and resources (people, energy, things) | [S] [iSixSigma](https://www.isixsigma.com/software/tools-complement-sipoc-and-help-uncover-details/), [Iowa template](https://dom.iowa.gov/document/sipoc-template) |
| IDEF0 ICOM | Input (transformed), Control (rules, constraints; top), Output, Mechanism (who/what performs; bottom). Each box needs at least one control and one output. | [V] [FIPS 183](https://nvlpubs.nist.gov/nistpubs/Legacy/FIPS/fipspub183.pdf) |
| Turtle diagram (ISO 9001 / IATF 16949 audits) | Process, inputs, outputs, with what (equipment), with whom (competence), how (methods, procedures), how many / measures (KPIs); often owner, suppliers, customers, risks | Not required by either standard; common in audits. [S] [16949store](https://16949store.com/articles/how-to-use-turtle-diagrams/), [Quentic](https://www.quentic.com/articles/the-turtle-diagram/) |
| DFD (structured analysis) | Process, data flows, stores, externals; balancing across levels | [S] see §5 |

**Recommended field list for one SE process step** (union of the above, no duplicates):

| Field | Meaning | From |
|---|---|---|
| id, name | Verb + object | IDEF0, functional basis |
| purpose | The need or requirement it serves | turtle "process" |
| trigger / entry criteria | When the step starts | IDEF0 control, SIPOC-R |
| inputs | Item, supplier step, required or optional | SIPOC, IDEF0 |
| controls | Rules, templates, standards, gate criteria the step obeys | IDEF0, turtle "how" |
| mechanisms | Who (role: agent, human) and with what (tool, skill, validator) | IDEF0, turtle "with whom / with what" |
| outputs | Item, **consumers**, the consumer's need, substitute check (below) | SIPOC, COPIS |
| exit criteria / measures | How you know the output is good; KPI | turtle "how many" |
| risks (optional) | What can go wrong | IATF practice |

**Usefulness test for each output.** Keep an output only if both are true:

1. **Consumer:** a named downstream step or person reads it and a stated need uses it (COPIS: start from the customer).
2. **No substitute:** no other output or source already gives that information, and the consumer cannot derive it cheaply from what it already has.

Otherwise the output is waste. Remove it, or merge it into the existing source.

Prior art for this test:

- **Lean overproduction and over-processing**: producing what the next process does not pull, or more than the customer needs. [S] [LEI waste](https://www.lean.org/lexicon/waste), [overprocessing chapter](https://uen.pressbooks.pub/opexintro/chapter/intro-to-overprocessing/)
- **Poppendieck, *Lean Software Development* (2003)**: "extra features" and "extra processes" (paperwork no one uses) as software waste. [S] [Wikipedia](https://en.wikipedia.org/wiki/Lean_software_development)
- **Value stream mapping**: label each step value-adding, necessary non-value-adding, or waste. [U]
- **Ackoff 1967, "Management Misinformation Systems"**: managers suffer more from "an over abundance of irrelevant information" than from a lack of relevant information; design should filter. This is the "consumer need" half. [S] [RePEc](https://econpapers.repec.org/RePEc:inm:ormnsc:v:14:y:1967:i:4:p:b147-b156)
- **DFD rules**: an output with no consumer is a dead end; a "grey hole" has inputs that cannot produce its outputs. [S] see §5
- **Single source of truth / DRY / database normalisation**: the "no substitute" half. If two outputs carry the same fact, one must be derived from the other. [U]

I found no single named method that states both halves together. The combination (consumer AND no substitute) seems to be SE's own. It is close to Lean "pull" plus normalisation.

## Recommendation for SE step 4.1

**Change, do not drop.** Rename 4.1 to **"Function structure"**. Model each function as a transformation with typed flows (§3). The tree stays, but only as the nesting of the structure, derived from it, and kept shallow.

Reasons:

1. In every source the value of functions is in the **flows** (interfaces, modules, derived requirements). A tree without flows mostly renames the requirements. That is the person's doubt, and SEBoK says the same.
2. A requirement states an ability a stakeholder gets. A function states a change of state of a flow (artefact or signal). The rule of change (§3) makes a function say something a requirement does not: what goes in, what comes out, and what changes.
3. Chapter 5 needs flows and stores: "an interface is owed where a flow between two functions crosses two elements" is the Capella / INCOSE allocation rule. Add: a store shared by two elements also owes an interface.
4. The morphological box (4.4) needs fairly independent rows. Cluster functions by their flows (function DSM, Stone's dominant-flow heuristic). The clusters are the rows, and the parents of the tree.
5. Flow closure (no producer, no consumer, grey hole) and balancing are cheap gap checks that feed requirements back to chapter 3 (Twin Peaks). Run them as validators.
6. Parnas, Bass et al. and Löwy warn against **function = module**. State in chapter 5 that elements come from options and quality requirements; functions are only allocated to them.
7. Keep decomposition to one or two levels. Suh: deeper functions depend on the chosen solution, so decompose further in chapter 5 (zigzag).

Proposed shape of 4.1:

- **Step 1, black box:** the overall function of SE, with all boundary flows (actors in, artefacts out).
- **Step 2, open the box:** functions as verb + object. Each has: id; trace to requirement(s) (zero allowed: enabling function); input flows; output flows; stores read and written; controls; optional mechanism hint (no solution choice yet). Each flow is a flow record (§3b): kind A/S/store/control, type, unit if numeric, producer, consumers, part of.
- **Step 3, cluster:** group by flows into parents (fn-a, fn-a.b). These are the 4.4 rows.
- **Validators:** every flow has a producer and a consumer (or an actor or store); no untyped flow (kind and type; unit for numeric content); type match at each join (same kind, consumer accepts producer type, same unit); a control is not transformed and no artefact is lost; each function passes the rule of change; children balance with the parent, by flow or declared part; every functional requirement has a function; report the renames ratio. Hand on to 4.4: connected row pairs and formal X marks from type mismatches (§3b); hand on to chapter 5: interface types from crossing flows.
- **Skip rule** (from §5): if most functions are renames, there are no enabling functions, no gaps and one likely element, write "4.1 skipped: functions equal requirements" and use the requirements (or open design decisions) as rows in 4.4.
- When the "system" is a process (for example SE's own steps), use the §6 field list: functions = process steps, flows = artefacts and signals, plus controls and mechanisms, plus the consumer-and-no-substitute test per output.

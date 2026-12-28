// The method cards that come with each step: the tag of each card, which is the name of its file in guidance/methods/.
package model

uses: {
	"1.0": tags: {"methods": true, "kickoff": true, "each-chapter-answers-its-own-question": true, "one-point-of-truth": true, "no-forward-assertions": true, "traces-point-to-what-is-consumed": true, "words-and-ids": true, "rules-pull-their-weight": true, "cynefin": true, "detail-before-adding": true, "a-measure-needs-a-case": true}
	"1.1": tags: {"methods": true, "function-analysis-and-ideality": true}
	"1.2": tags: {"methods": true, "function-analysis-and-ideality": true, "rca-on-an-a3": true}
	"1.4": tags: {"methods": true, "prior-art-before-solutions": true, "existing-solutions-are-alternatives": true, "old-systems-are-input": true}
	"1.5": tags: {"methods": true, "kano": true, "a-measure-needs-a-case": true}
	"1.6": tags: {"methods": true, "fmea": true, "raid-register": true, "prioritization": true, "technical-debt": true}
	"2.0": tags: {"methods": true, "kickoff": true, "each-chapter-answers-its-own-question": true, "one-point-of-truth": true, "no-forward-assertions": true, "traces-point-to-what-is-consumed": true, "words-and-ids": true, "rules-pull-their-weight": true, "cynefin": true, "detail-before-adding": true, "a-measure-needs-a-case": true}
	"2.1": tags: {"methods": true, "story-shape": true}
	"2.2": tags: {"methods": true, "interface-requirements": true}
	"2.3": tags: {"methods": true, "use-case-shape": true}
	"3.0": tags: {"methods": true, "kickoff": true, "each-chapter-answers-its-own-question": true, "one-point-of-truth": true, "no-forward-assertions": true, "traces-point-to-what-is-consumed": true, "words-and-ids": true, "rules-pull-their-weight": true, "cynefin": true, "detail-before-adding": true, "a-measure-needs-a-case": true}
	"3.1": tags: {"methods": true, "fmea": true, "applicability-matrix": true, "iso-25010-qualities": true}
	"3.2": tags: {"methods": true, "requirement-record": true, "requirement-template": true, "interface-requirements": true, "detail-before-adding": true, "a-measure-needs-a-case": true, "requirements-pyramid": true, "ieee-29148-checklist": true, "prioritization": true}
	"3.3": tags: {"methods": true, "iso-25010-qualities": true, "requirement-record": true, "requirement-template": true, "detail-before-adding": true, "a-measure-needs-a-case": true, "quality-attribute-scenario": true, "utility-tree": true, "planguage": true, "timing-budgets": true}
	"3.4": tags: {"methods": true, "raid-register": true, "prioritization": true, "technical-debt": true}
	"3.5": tags: {"methods": true, "ieee-29148-checklist": true}
	"4.0": tags: {"methods": true, "kickoff": true, "each-chapter-answers-its-own-question": true, "one-point-of-truth": true, "no-forward-assertions": true, "traces-point-to-what-is-consumed": true, "words-and-ids": true, "rules-pull-their-weight": true, "cynefin": true, "detail-before-adding": true, "a-measure-needs-a-case": true, "architecture-content-spine": true, "frame": true, "function-tree-and-element-tree": true, "morphological-analysis": true, "decision-model": true, "dsm-and-dmm": true, "governance-rules": true, "views-and-arc42": true}
	"4.1": tags: {"methods": true, "utility-tree": true, "function-structure": true, "clustering-a-structure": true, "scoring-a-structure": true}
	"4.2": tags: {"methods": true, "decision-criterion": true, "decision-model": true, "prioritization": true}
	"4.4": tags: {"methods": true, "function-structure": true, "morphological-analysis": true}
	"5.0": tags: {"methods": true, "kickoff": true, "each-chapter-answers-its-own-question": true, "one-point-of-truth": true, "no-forward-assertions": true, "traces-point-to-what-is-consumed": true, "words-and-ids": true, "rules-pull-their-weight": true, "cynefin": true, "detail-before-adding": true, "a-measure-needs-a-case": true, "decision-model": true, "design-for-testability": true}
	"5.1": tags: {"methods": true, "decision-criterion": true}
	"5.2": tags: {"methods": true, "experiment": true}
	"5.5": tags: {"methods": true, "function-structure": true, "scoring-a-structure": true, "dsm-and-dmm": true, "clustering-a-structure": true, "trace-view": true}
	"5.6": tags: {"methods": true, "trace-view": true}
	"6.0": tags: {"methods": true, "kickoff": true, "each-chapter-answers-its-own-question": true, "one-point-of-truth": true, "no-forward-assertions": true, "traces-point-to-what-is-consumed": true, "words-and-ids": true, "rules-pull-their-weight": true, "cynefin": true, "detail-before-adding": true, "a-measure-needs-a-case": true, "risk-based-testing": true, "test-design": true}
	"6.7": tags: {"methods": true, "walking-skeleton": true}
	"7.0": tags: {"methods": true, "kickoff": true, "each-chapter-answers-its-own-question": true, "one-point-of-truth": true, "no-forward-assertions": true, "traces-point-to-what-is-consumed": true, "words-and-ids": true, "rules-pull-their-weight": true, "cynefin": true, "detail-before-adding": true, "a-measure-needs-a-case": true, "dsm-and-dmm": true, "trace-view": true, "walking-skeleton": true, "technical-debt": true, "architecture-review": true}
}

// What to read for each chapter: its steps, each with its cards.
reads: {
	"1": "1.1: function analysis and ideality; 1.2: function analysis and ideality, rca on an a3; 1.4: prior art before solutions, existing solutions are alternatives, old systems are input; 1.5: kano, a measure needs a case; 1.6: fmea, raid register, prioritization, technical debt"
	"2": "2.1: story shape; 2.2: interface requirements; 2.3: use case shape"
	"3": "3.1: fmea, applicability matrix, iso 25010 qualities; 3.2: requirement record, requirement template, interface requirements, detail before adding, a measure needs a case, requirements pyramid, ieee 29148 checklist, prioritization; 3.3: iso 25010 qualities, requirement record, requirement template, detail before adding, a measure needs a case, quality-attribute scenario, utility tree, planguage, timing budgets; 3.4: raid register, prioritization, technical debt; 3.5: ieee 29148 checklist"
	"4": "4.1: utility tree, function structure, clustering a structure, scoring a structure; 4.2: decision criterion, decision model, prioritization; 4.4: function structure, morphological analysis"
	"5": "5.1: decision criterion; 5.2: experiment; 5.5: function structure, scoring a structure, dsm and dmm, clustering a structure, trace view; 5.6: trace view"
	"6": "6.1: interface requirements; 6.3: interface requirements; 6.7: walking skeleton"
	"7": "those that come with this kickoff"
}

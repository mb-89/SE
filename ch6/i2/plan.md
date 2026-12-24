# 6.7 Work plan

The green points are the only milestones: a green point is the package after which a test can first pass. Progress counts the tests that pass (6.7).
The runner of the cases reads this table: a case is due when the packages it needs are merged (`se/tests/cases/casegen/needs.go`). The packages stand in
`packages.yaml` and the streams in `streams.yaml`. A round is one package for each of three workers.

## Green points

| Kind | Test | Green point | Round | Needs |
|---|---|---|---|---|
| integration | IT28 (Q11.c) | AT1.4 | 15 | AT1.4, HUB1.2, MSG1.1, MSG1.2, MSG1.3 |
| integration | IT29 (Q11.d) | AT1.5 | 18 | AT1.5, CL1, PR1 |
| integration | IT35 (Q3.a) | PS3.1 | 25 | PS3.1, RG1.7, SH1.1 |
| integration | IT20 (F64.b) | PS3.5 | 28 | PS3.5, RG1.6 |
| integration | IT17 (F57.h) | LN2.2 | 32 | IS1.4, LN2.2, PL1.3 |
| integration | IT12 (F54.c) | LN1.3 | 35 | IS1.3, LN1.3, LN1.4 |
| integration | IT10 (F44.d) | PS2.2 | 37 | DI1.1, PS2.2 |
| integration | IT4 (F22.c) | BD1.2 | 41 | BD1.2, LN2.2 |
| integration | IT37 (Q9.b) | PS5.2 | 47 | PG4, PS5.2 |
| integration | IT27 (IF6.d) | VC3.2 | 50 | VC1.4, VC3.2 |
| integration | IT1 (C1.a) | AB3.1 | 53 | AB3.1, IS1.2, WE1.1, WQ3.1 |
| integration | IT23 (IF4.f) | AB6 | 55 | AB6, PG1.5 |
| integration | IT34 (Q20) | BD1.3 | 55 | BD1.3, RG1.2 |
| story | story-03-continue-a-project | AB6 | 55 | AB5, AB6, EX1.1, MF1.1, WQ1.1, WQ1.2, WQ4.2 |
| integration | IT3 (F1.d) | IN1.4 | 60 | CK5.4, IN1.4 |
| story | story-01-first-run | IN1.5 | 60 | AB1.1, AB1.3, AB5, EX1.1, IN1.1, IN1.2, IN1.3, IN1.5, RG1.5, RG1.6 |
| story | story-06-remove-se | IN1.7 | 60 | IN1.7 |
| story | story-08-read-the-work-without-se | IN1.7 | 60 | DOC1.1, IN1.7 |
| integration | IT31 (Q17.b) | IN1.8 | 61 | HUB1.1, IN1.8 |
| integration | IT32 (Q17.c) | IN1.8 | 61 | IN1.8, MF1.2, MSG1.3 |
| story | story-10-bless-a-work-item | PG11 | 63 | CP1, IT1.3, PG11, PG5, WQ5.2, WQ5.4 |
| integration | IT36 (Q4.b) | PG15 | 64 | DOC1.2, PG15 |
| integration | IT14 (F57.a) | PG6 | 65 | PG6, PL1.1 |
| integration | IT15 (F57.b) | PG6 | 65 | AT1.1, AT1.2, AT1.3, DI1.1, PG6, WQ7.1 |
| integration | IT22 (IF4.c) | PG2.3 | 65 | PG1.1, PG1.4, PG15, PG2.3, PG5 |
| integration | IT24 (IF5.b) | PG2.3 | 65 | PG1.3, PG2.2, PG2.3 |
| integration | IT5 (F31.a) | PG9 | 66 | BD1.1, CK2.1, PG9 |
| story | story-03.2-feed-forward-a-late-idea | PG9 | 66 | AB5, AB6, CK2.1, LN1.1, PG5, PG8, PG9, PS5.1, WQ1.2 |
| story | story-11-build-your-product-on-two-fronts | PG7 | 66 | CP1, IT1.3, PG11, PG5, PG6, PG7, PL1.2, WQ5.2, WQ7.1 |
| integration | IT8 (F43) | PS1.4 | 67 | PS1.1, PS1.3, PS1.4 |
| integration | IT9 (F44.c) | PS2.4 | 68 | PG1.4, PS2.4 |
| story | story-03.1-change-how-se-behaves | PS3.2 | 68 | AB5, AB6, IN1.8, LOG1.1, PS3.2, RG1.5, ST1.2 |
| story | story-05-deliver | PS3.2 | 68 | AB6, CK5.1, CK5.4, PG14, PG5, PS3.2, RG1.6 |
| story | story-07-se-learns-from-its-own-work | PS3.2 | 68 | AB5, AB6, LN1.1, LN2.2, LN2.4, PG12, PG5, PS3.2 |
| story | story-04-work-on-a-foreign-project | PS4.2 | 69 | AB5, PS3.2, PS4.1, PS4.2 |
| integration | IT21 (F8.e) | ST1.3 | 71 | LN1.1, ST1.3 |
| integration | IT30 (Q13) | PS7 | 71 | AB3.3, PS7 |
| story | story-02-start-a-project | PS6 | 71 | AB5, AB6, EX1.1, PS3.2, PS6, VC2.1 |
| story | story-09-develop-and-release-se | ST1.7 | 72 | AB5, AB6, BM1.2, CK5.1, RG1.6, ST1.7 |
| story | story-15-share-for-review-and-discuss-in-a-call | UN1 | 73 | PG3.3, TL1.2, TL2.3, UN1 |
| integration | IT26 (IF6.b) | WQ2.3 | 74 | IS1.1, SB1, VC3.1, WQ2.1, WQ2.2, WQ2.3 |
| integration | IT7 (F4.e) | WQ1.5 | 74 | UN1, WQ1.5 |
| integration | IT13 (F57.c) | WQ3.3 | 75 | CP1, WQ3.2, WQ3.3 |
| integration | IT16 (F57.d) | WQ3.5 | 75 | IS1.2, SB1, WE1.2, WQ3.5 |
| integration | IT2 (C1.d) | WQ3.4 | 75 | WQ3.2, WQ3.4 |
| integration | IT25 (IF5.c) | WQ3.5 | 75 | AB3.2, WQ3.5 |
| integration | IT18 (F57.i) | WQ5.7 | 77 | PG11, WQ5.7 |
| integration | IT11 (F53.a) | WQ7.4 | 78 | PG6, WQ7.4 |
| story | story-12-run-the-build-in-streams | WQ7.4 | 78 | AB6, IT1.3, PG1.2, PG5, PG7, PG8, PL1.2, PS5.1, PS5.2, ST1.2, WQ7.4 |
| integration | IT19 (F58.a) | WQ7.5 | 79 | PG7, PL1.2, WQ7.5 |
| integration | IT6 (F4.d) | WQ7.6 | 79 | IN1.6, WQ7.6 |

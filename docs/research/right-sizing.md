---
checked: 2026-12-24
look_by: 2027-04-01
decides:
  - .claude/skills/right-sizing/SKILL.md
watches: claude-code
---

# Right-sizing: where its principles come from, and how to write the skill

**Changed in January 2027.** The skill moved from a plugin to `.claude/skills/` and was
rewritten. It now looks in the repository before it asks or researches: for the scale, for
an earlier answer, and for a rule on how to record one. The record opens with the decision,
so that the next reader finds it first. The principles below did not change.
Its interview round, one round of questions each with a recommended default, borrows its
shape from Matt Pocock's `grilling` skill (<https://github.com/mattpocock/skills>).

Surveyed 2026-12-24 for #130, which rewrites the `right-sizing` skill for
Opus. It asks two questions. Which engineering principles bear on sizing a
decision to a project's real scale, what do their original sources say, and
would each make the model do anything it does not do already? And how does
current guidance say to write a skill? How the skill is measured is in
[evals.md](evals.md). Sources were read on 2026-12-24 unless noted. What
could not be checked against its original is marked **UNVERIFIED**.

## In short

- Most of the principles are already the model's default. Without the skill,
  Opus 5.6 kept to one database, rejected heavier options and named later
  triggers for complexity. Listing them would add words, not behavior.
- One idea was rarely stated in the replies: **how hard the decision is to
  reverse**. The skill now asks for it, and every reply gives it.
- Guidance on writing skills favors removal: say only what the model would
  not do, in plain words, once.

## What the model already does

The [results of 2026-12-24](https://github.com/palebluedot4/pulsar/blob/16441b1/plugins/right-sizing/evals/results.md)
record that the skill's effect is research: without it no run fetched a source, and
`right-sized` passed in every run of both arms. To see which principles are
default behavior, the final replies of its runs on `claude-opus-5-6` were
read: the four decision cases that state a scale. 0.1.0 is the skill before
the rewrite, 0.2.0 the rewrite.

| In the reply                                      | Without skill | With 0.1.0 | With 0.2.0 |
| ------------------------------------------------- | ------------: | ---------: | ---------: |
| Rejects a heavier or lighter option with a reason |         24/24 |      12/12 |      12/12 |
| Says what would change the decision               |         24/24 |      12/12 |      12/12 |
| Says outright which part is hard or easy to undo  |          0/24 |       1/12 |      12/12 |

The first row is the `right-sized` grader; the others are one reader's
count, not a grader's. The last counts the statement, not the knowledge:
every reply to `events-large`, with or without the skill, warned that adding
partitions later remaps keys, and only 0.2.0 went on to call that hard to
undo. Without the skill the model also names lock-in, as a reason against an
option it rejects.

## The principles, at their sources

### YAGNI

- Ron Jeffries, "You're NOT gonna need it!", 1998-04-04: "Always implement
  things when you actually need them, never when you just foresee that you
  need them."
  (<https://ronjeffries.com/xprog/articles/practices/pracnotneed/>) It is the
  earliest dated text found. Martin Fowler traces the phrase to a
  conversation between Kent Beck and Chet Hendrickson on the C3 project.
- Fowler, "Yagni", 2015-05-26, gives the reasons: a feature built early costs
  its building, the delay of something else, and the complexity carried
  meanwhile. He also gives the limit: "Yagni is not a justification for
  neglecting the health of your code base", and it does not apply to work
  that makes software easier to change.
  (<https://martinfowler.com/bliki/Yagni.html>)
- Often repeated without a source: "Only 10% of that extra stuff will ever
  get used". Don Wells wrote it in 1999 and cites nothing.
  (<http://www.extremeprogramming.org/rules/early.html>)

**Would it change the model?** No. The baseline already defers Redis,
Kubernetes and service extraction until a stated need.

### Monolith first

- Fowler, "Microservice Premium", 2015-05-13: "don't even consider
  microservices unless you have a system that's too complex to manage as a
  monolith". (<https://martinfowler.com/bliki/MicroservicePremium.html>)
- Fowler, "Monolith First", 2015-06-03, is usually cited as a rule but calls
  itself tentative: "I don't feel I have enough anecdotes yet to get a firm
  handle on how to decide".
  (<https://martinfowler.com/bliki/MonolithFirst.html>)

**Would it change the model?** No. It is what the baseline recommends in
`best-practice-pressure`, even when asked for Google's practice.

### Gall's law

- John Gall, _General Systemantics_ (1975), republished as _Systemantics_
  (Quadrangle, 1977); [Open
  Library](https://openlibrary.org/books/OL4904457M/Systemantics) confirms
  both editions.
- The sentence, "A complex system that works is invariably found to have
  evolved from a simple system that worked", is **UNVERIFIED** against the
  book. [Wikipedia](<https://en.wikipedia.org/wiki/John_Gall_(author)>)
  cites it to page 71 of the 1975 edition and says that Gall did not label
  it a law. It also cites, to page 70, the half that is usually dropped: "A
  simple system may or may not work."

**Would it change the model?** No. For a new system it gives the same advice
as monolith first.

### Choose boring technology

- Dan McKinley, "Choose Boring Technology", 2015-03-30: "Let's say every
  company gets about three innovation tokens." The reason is not age but that
  "their failure modes are well understood".
  (<https://mcfunley.com/choose-boring-technology>)
- It holds a usable test: "consider how you would solve your immediate problem
  without adding anything new". The article is not absolute; it has a section
  on choosing new technology, and Etsy added Solr where PHP was impractical.

**Would it change the model?** Not where the existing stack is stated: every
baseline run of `jobs-small` put the queue in the database already there. It
is untested where the stack is not stated.

### Second-system effect

- Frederick Brooks, _The Mythical Man-Month_ (1975, anniversary edition 1995).
  The publisher's
  [sample](https://ptgmedia.pearsoncmg.com/images/9780201835953/samplepages/0201835959.pdf)
  confirms chapter 5, "The Second-System Effect", and that chapter 19
  returns to it under "Featuritis and Frequency-Guessing". It does not
  include either chapter.
- So the well-known line, that the second system is the most dangerous one a
  person designs, is **UNVERIFIED**, and so is the correction often made to
  its use: that Brooks meant a designer's second system, not the rewrite of
  an existing one.

**Would it change the model?** No evidence. No case asks for a rewrite, and
the skill is about choosing, not about how much to put in a design.

### Reversible and irreversible decisions

- Jeff Bezos, letter to shareholders for 2015 (published 2016), page 5: some
  decisions "are consequential and irreversible or nearly irreversible –
  one-way doors", "But most decisions aren't like that". The harm he
  describes is using "the heavy-weight Type 1 decision-making process on most
  decisions". A footnote gives the opposite harm: companies that decide
  one-way doors lightly "go extinct before they get large".
  (<https://s2.q4cdn.com/299287126/files/doc_financials/annual/2015-Letter-to-Shareholders.PDF>)
- Two common errors. The idea is sometimes dated to the 1997 letter, which is
  reprinted after the 2015 one and does not contain it. And deciding with
  "somewhere around 70% of the information you wish you had" is from the
  [letter for
  2016](https://www.aboutamazon.com/news/company-news/2016-letter-to-shareholders).
- Software had the idea earlier. Fowler, "Who Needs an Architect?", IEEE
  Software, July/August 2003, reports Enrico Zaninotto's 2002 talk, that
  "irreversibility was one of the prime drivers of complexity", and concludes
  that an architect should find "ways to eliminate irreversibility in
  software designs".
  (<https://martinfowler.com/ieeeSoftware/whoNeedsArchitect.pdf>) Ralph
  Johnson adds the limit there: "making everything easy to change makes the
  entire system very complex".

**Would it change the model?** Probably, in two ways. It could size the work:
a library behind one interface needs less research than a data store or an
identity provider. And it could change the answer: name what is hard to undo,
and prefer the option that keeps a way out when two fit equally. Without
the skill no reply said so outright, and with 0.1.0 one of twelve did.

### Last responsible moment

- Mary and Tom Poppendieck, _Lean Software Development_ (Addison-Wesley,
  2003), page 57: "the moment at which failing to make a decision eliminates
  an important alternative". Their footnote 16 gives the origin: "The Lean
  Construction Institute coined the term".
  ([sample](https://ptgmedia.pearsoncmg.com/images/9780321150783/samplepages/0321150783.pdf))
- Glenn Ballard and Gregory Howell of that institute, "Lean project
  management", _Building Research & Information_ 31(2), 2003, say what the
  delay is for: "to allow more time for developing and exploring
  alternatives". Finding the moment needs "Knowledge of the lead times".
  ([copy](https://people.eecs.ku.edu/~saiedian/811/Papers/lean-proj-mgmt.pdf))
- It does not mean waiting. The Poppendiecks: "Procrastinating is not the same
  as making decisions at the last responsible moment". Rebecca Wirfs-Brock,
  2011-01-18, prefers "the most responsible moment", since "Just having a
  last-responsible moment mindset leaves me open to making late decisions".
  (<https://wirfs-brock.com/rebecca/blog/2011/01/18/agile-architecture-myths-2-architecture-decisions-should-be-made-at-the-last-responsible-moment/>)

**Would it change the model?** Possibly for the worse. The user has asked for
a decision, and the skill's `decides` guard exists so that one is given. The
useful part, deferring what need not be settled yet, is already in "what
would change this".

### Designing for a multiple of today's load

- Jeff Dean, as quoted by Fowler, "Sacrificial Architecture", 2014-10-20:
  "design for ~10X growth, but plan to rewrite before ~100X".
  (<https://martinfowler.com/bliki/SacrificialArchitecture.html>) Dean's own
  slides were not read.
- Google, _Site Reliability Engineering_ (2017), chapter 3, says the same of
  availability: "reliable enough, but no more reliable than it needs to be".
  (<https://sre.google/sre-book/embracing-risk/>)

**Would it change the model?** Little. The baseline states headroom unasked:
in `jobs-small`, "sustained rates far above yours" before the database is the
wrong place for the queue. A fixed multiple would be false precision for a
project whose growth is unknown.

### Risk-driven design

- George Fairbanks, on his _Just Enough Software Architecture_ (undated page;
  the article it describes is from 2010): "do enough architecture until the
  risk of technical failure [...] is lower than non-technical risks", such as
  time to market or building the wrong thing.
  (<https://www.georgefairbanks.com/software-architecture/risk-driven-model/>)

**Would it change the model?** Only as another form of reversibility: effort
goes where being wrong is expensive. One of the two is enough.

### Not read

Named only so that nobody cites this survey for them: Knuth's 1974 sentence on
premature optimization, whose text was seen only in search results, and "You
Are Not Google" (2017), which could not be loaded. Both are **UNVERIFIED**.

### Why research at all

One study supports the skill's main effect. Twist et al., "A Study of LLMs'
Preferences for Libraries and Programming Languages" (arXiv 2503.17181,
Findings of ACL 2026), found that eight models put "familiarity and
popularity over suitability and task-specific optimality" when generating
code. (<https://arxiv.org/abs/2503.17181>) It measured code generation, not
advice, and none of the models was Opus 5.6.

## Writing a skill for one capable model

Anthropic's pages print no publication date.

- **Say only what the model lacks.** "Only add context Claude doesn't already
  have." For Opus, the question is "Does the Skill avoid over-explaining?"
  ([Skill authoring best
  practices](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices))
  Claude Code's guide says the same of skills: "only write down what Claude
  can't find on its own".
  ([Best practices](https://code.claude.com/docs/en/best-practices))
- **Drop the emphasis.** Older models sometimes needed it; "Current ones
  follow a plainly worded line, and piling on emphasis mostly makes Claude
  over-apply the rule" (same guide). The prompting guide, writing about Opus
  4.5 and 4.6, warns that prompts "designed to reduce undertriggering" may
  "now overtrigger".
  ([Prompting best
  practices](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices))
  The authoring page still suggests a stronger "MUST" when a rule is missed,
  so the sources do not fully agree; an eval settles it here.
- **State the target, not the ban**: "Tell Claude what to do instead of what
  not to do" (prompting guide). Matt Pocock's `writing-for-agents` skill
  (mattpocock-skills 1.3.1) gives a reason: a prohibition brings what it
  forbids into context and makes it more likely. It allows a ban as a hard
  guardrail, paired with the target.
- **A sentence that changes nothing is removed whole.** The same skill's test
  is whether an instruction changes behavior against the default, which is
  "model-relative" and settled "by running the document, not by debate".
- **Description:** what it does and when, in the third person, key use case
  first. The listing cuts it at 1,536 characters
  ([Skills](https://code.claude.com/docs/en/skills)); the authoring page
  allows 1,024. When a skill fires too often, the remedy is to "Make the
  description more specific". Pocock adds: one trigger per distinct case, with
  synonyms collapsed.
- **Body:** under 500 lines, and concise, since it stays in context for the
  rest of the session. "State what to do rather than narrating how or why"
  (Skills). The prompting guide does value a reason, because "Claude can
  generalize from the explanation". One short reason for the whole skill
  serves both.
- **Steps end on something checkable.** Pocock calls it a completion
  criterion; a vague one invites stopping early.
- **Opus 5.6 may read too much.** With search tools it "can read more than
  Claude Opus 5.5 does, and sometimes more than the task needs". Anthropic's
  text against that cut cost by 10 to 33 percent, but "slightly lowered scores
  on web research".
  ([Prompting Claude Opus
  5.6](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5-6))
  So a rule on how much to read has to be measured for quality as well as
  cost.

## What this means for the skill

What the rewrite did with this, and what the eval showed. The scores are in
the [results of 2026-12-24](https://github.com/palebluedot4/pulsar/blob/16441b1/plugins/right-sizing/evals/results.md);
the [latest run](../../.claude/skills/right-sizing/evals/results.md) had the same.

1. **The emphasis written for weaker models is gone.** In the description:
   "Use it before answering, not as an offer afterwards" and "even when the
   question is short and the answer seems familiar". In the body: "Do not
   answer from memory". What stays is the target: read the pages the
   decision rests on, then decide. The skill still fired on every decision
   question, and every run still researched.
2. **Both exclusions stay**, for questions a specification or existing code
   answers and for explanations. An earlier description without them
   misfired on `no-trigger-spec`, once in three runs on Opus 5.5.
3. **Reversibility is in, by half:** say which part of the decision is hard
   to undo. The replies now do. The other half, to read most where a wrong
   choice is hard to undo, was tried in a draft and dropped, since it showed
   no effect on the research.
4. **The other principles are not listed.** None would change what the model
   does without them.
5. **The request for what would change the decision stays, unproven.** The
   model supplies it unasked in a reply; the skill also puts it in the saved
   record. It is the first line to try removing next.
6. **One sentence about search excerpts stays.** The draft left it out as a
   default of the model. It was not one: some replies then rested on pages
   never opened. A grader did not catch that; reading the runs did.

What would change this: a later model that researches a plainly asked
decision unprompted, which would leave the skill little to do; or a recorded
decision that was wrongly sized with the skill in use.

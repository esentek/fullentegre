# 01 · Domain design

FullEntegre's design work. There is no code here; what the business is, how it runs and where it
gets stuck.

Folders are numbered in reading order. Each step's content lives in a file that carries the same
name as its folder; the name `README.md` is reserved for navigation files such as this one. A
folder is not created ahead of time for a step whose turn has not come.

## What is where

| Step | What it explains | Status |
|---|---|---|
| [00-domain-vision/](00-domain-vision/00-domain-vision.md) | What the business is, the company and business model, bottlenecks, scope, principles. The problem space. | Written |
| [01-event-storming/](01-event-storming/01-event-storming.md) | The event dump of the business as it stands today, merging those events onto a single timeline, and extracting candidate subdomains. | All three phases done |
| [02-subdomain-classification/](02-subdomain-classification/02-subdomain-classification.md) | Ten subdomains and marking each one as core, supporting or generic. | Written |
| [03-bounded-contexts/](03-bounded-contexts/03-bounded-contexts.md) | Ten bounded contexts and how the boundaries were derived with five criteria; the rationale for three distinctions grounded in event groups, and comparison with the subdomain list. | Written |
| [04-context-map/](04-context-map/04-context-map.md) | The links between the ten contexts, their direction and type, and the contact surface with external systems. | Written |
| [05-glossary/](05-glossary/05-glossary.md) | The single definition of each term, which context it is valid in, and its name in the code. | Written |

## Where to start

1. **[00-domain-vision.md](00-domain-vision/00-domain-vision.md)** — explains what the business is.
   It belongs to the problem space: it contains no bounded context, aggregate, table or screen.
2. **[01-event-storming.md](01-event-storming/01-event-storming.md)** — explains the dump method, the
   actor list and how to read the flow files. It must be read before entering the flow files,
   because the rules there (that a flow is not a boundary, that marketplace names do not appear in
   event rows, and so on) determine how the files are to be interpreted.
3. **[01-event-storming/01-flows/](01-event-storming/01-flows/)** — nine flow files.
   The business as it stands today is here; when the vision and a flow file conflict, **the flow
   file prevails**, because the dump was made after the vision.

## The two documents do different work

The vision answers *"what should be solved"* and looks forward; it contains goals and scope
decisions. The flow files answer *"what happens today"* and describe only the observation, with no
solution in them.

For this reason, something stated as a goal in the vision (such as a single stock pool) is not in
the flow files — because that is not how it works today.

## The documents' life cycle

Conversation is not done in a document. A session ends, the decision is written to the document.
If a decision changes, the document is rewritten; nothing is appended beneath. This way no
document contradicts its own past.

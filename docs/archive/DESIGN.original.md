# Design System: Baseline

> Website Performance Observability
> Measure. Monitor. Understand.

---

## 1. Product Design Intent

Baseline is a single-user website performance observability application for freelancers and agencies.

The product wraps Google PageSpeed Insights / Lighthouse, monitors multiple URLs, stores historical audit results, and helps users understand whether website quality is improving, stable, or drifting over time.

The interface must therefore feel like a **precision measurement instrument**, not a generic SaaS administration template.

### Core Product Metaphor

```text
BASELINE
    ↓
MEASURE
    ↓
SIGNAL
    ↓
DRIFT
    ↓
ACTION
```

Every major interface decision should reinforce this sequence.

### Design Personality

| Attribute          | Direction |
| ------------------ | --------: |
| Technical          |      9/10 |
| Professional       |      9/10 |
| Data-driven        |     10/10 |
| Minimal            |      8/10 |
| Premium            |      8/10 |
| Experimental       |      6/10 |
| Playful            |      2/10 |
| Enterprise         |      6/10 |
| Developer-oriented |      9/10 |

The product should feel:

> Quietly precise.

It should not feel:

- Cyberpunk
- Gamer-like
- AI-generated
- Neon-heavy
- Consumer fitness dashboard
- Generic Bootstrap admin
- Generic startup SaaS
- Glassmorphism showcase

---

# 2. Taste Skill Configuration

The project uses the current Taste Skill v2 design philosophy.

```text
DESIGN_VARIANCE = 7
MOTION_INTENSITY = 5
VISUAL_DENSITY = 6
```

### DESIGN_VARIANCE = 7

Use:

- asymmetrical content proportions
- varied section sizes
- strong typographic hierarchy
- editorial data layouts
- intentional negative space
- non-uniform but systematic compositions

Avoid:

- repetitive equal-width card grids
- every section having identical padding
- centered hero layouts
- dashboard-template composition

### MOTION_INTENSITY = 5

Motion should communicate:

- audit progress
- state changes
- score changes
- chart drawing
- navigation transitions
- interaction feedback

Motion must remain functional.

Do not use:

- constant floating animations
- excessive parallax
- decorative particle effects
- excessive spring physics
- animation for animation's sake

### VISUAL_DENSITY = 6

Baseline is data-oriented.

The UI must show enough information to be useful to a freelancer or agency while maintaining generous spacing.

Target:

```text
Information density: medium-high
Visual noise: low
Whitespace: intentional
```

---

# 3. Visual Theme

## Precision Instrument / Technical Observatory

The interface should resemble a modern measurement instrument.

Visual references:

- laboratory instruments
- engineering dashboards
- observability systems
- premium developer tools
- editorial data visualization
- scientific measurement interfaces

The UI should communicate:

> "This application measures something real."

Use:

- calibration lines
- measurement ticks
- thin structural borders
- technical metadata
- timestamps
- baseline indicators
- delta indicators
- restrained data visualization
- compact status labels

Do not use decorative elements that have no semantic purpose.

---

# 4. Brand Identity

## Product Name

Baseline

## Descriptor

Website Performance Observability

## Primary Message

```text
Know when your website drifts.
```

## Supporting Message

```text
Monitor performance, accessibility, SEO, and technical quality over time.
```

## Brand Principle

Baseline does not simply report a score.

It establishes a baseline and shows how the website moves away from or toward that baseline.

---

# 5. Color System

The application uses a dark neutral foundation with one primary brand accent.

## Core Palette

```text
Obsidian Canvas       #0B0F0D
Primary Surface       #111614
Secondary Surface     #151A17
Elevated Surface      #1A201D

Primary Text          #F2F5F3
Secondary Text        #A4ADA7
Muted Text            #737C76

Structural Border     #28302B
Subtle Border         #1E2521

Signal Green          #B8E986
Signal Green Dark     #8DB95B
```

## Semantic Status Colors

Semantic colors are allowed only when communicating actual status.

```text
Good / Success        #B8E986
Warning               #E8C766
Error / Critical      #F07C67
Neutral / Pending     #8B9490
```

Semantic colors must never become decorative accents.

---

# 6. Category Visualization Rules

The PRD defines four Lighthouse categories:

```text
Performance
Accessibility
Best Practices
SEO
```

These categories must remain visually distinguishable.

However, the brand should not become a four-color rainbow dashboard.

Use:

- Signal Green for the currently selected / emphasized category
- neutral white/gray for secondary categories
- subtle semantic tints only when necessary
- line style, labels, icons, and position to differentiate categories

Recommended chart treatment:

```text
Performance       solid line
Accessibility     dashed line
Best Practices    dotted line
SEO               thin solid line
```

The selected series receives the primary Signal Green emphasis.

This preserves the four-category requirement without destroying brand consistency.

---

# 7. Typography

## Primary Typeface

Geist Sans

## Data Typeface

Geist Mono

### Usage

Geist Sans:

- page titles
- navigation
- labels
- buttons
- descriptions
- table content

Geist Mono:

- scores
- timestamps
- audit IDs
- metric values
- technical metadata
- URL information where appropriate
- API/status metadata

### Type Hierarchy

```text
Display / Hero       64-80px
Page Heading         36-48px
Section Heading      20-24px
Card Heading         14-16px
Body                 14-16px
Metadata             11-13px
Technical Label      10-12px
```

Use typography contrast instead of excessive containers.

---

# 8. Layout System

## Global Grid

Desktop:

```text
Sidebar       236px
Main content  remaining width
Outer padding 32px
Section gap   24-40px
```

Tablet:

```text
Sidebar collapses
Main padding: 24px
```

Mobile:

```text
No persistent desktop sidebar
Top navigation
Horizontal padding: 16px
Single-column content
```

---

# 9. Navigation

The primary application navigation is a compact left sidebar on desktop.

```text
BASELINE

Overview
Monitors
Activity
Settings
```

Bottom section:

```text
System Status

Admin
owner@baseline.dev
```

### Active Navigation

Active item uses:

- subtle Signal Green indicator
- slightly elevated surface
- green icon accent
- no large filled pill

Avoid oversized rounded navigation pills.

---

# 10. Application Shell

Desktop shell:

```text
┌────────────────────────────────────────────────────────────┐
│                                                            │
│ SIDEBAR │ MAIN CONTENT                                    │
│         │                                                  │
│         │ Page Header                                     │
│         │                                                  │
│         │ Primary Content                                 │
│         │                                                  │
│         │ Supporting Content                               │
│                                                            │
└────────────────────────────────────────────────────────────┘
```

The sidebar must remain visually quiet.

The main content owns the hierarchy.

---

# 11. Overview Dashboard

Route:

```text
/
```

Purpose:

Give the user an immediate answer to:

1. How healthy are my monitored websites?
2. What changed recently?
3. Which metric needs attention?
4. When was the last audit?
5. What should I inspect next?

---

## Dashboard Header

```text
Overview

Monitor your websites and track performance over time.

[ + Add Monitor ]
```

Header metadata may display:

```text
SYSTEM OPERATIONAL
18:42:09 WIB
18 Aug 2026
```

---

# 12. Site Health Summary

The dashboard begins with the aggregate health of the monitored environment.

Example:

```text
SITE HEALTH

92
GOOD

↑ 6.4% vs 7 days ago
```

Include a compact trajectory visualization.

The score must not be represented only as a giant circular gauge.

Prefer:

- large number
- status word
- delta
- small trajectory chart

---

# 13. Lighthouse Score Summary

Display all four required categories:

```text
PERFORMANCE       94
ACCESSIBILITY     98
BEST PRACTICES    91
SEO               97
```

Each score should contain:

- score
- category label
- delta from previous audit
- threshold indicator
- optional miniature trajectory

The component must remain useful at all responsive breakpoints.

---

# 14. Score Semantics

The existing PRD defines:

```text
< 50      Red
50-89     Orange
90+       Green
```

Preserve this functional meaning.

However, do not use large colored backgrounds.

Preferred presentation:

```text
94
GOOD

───────────────●
0            100
```

Color should appear primarily on:

- status
- indicator
- delta
- threshold
- chart emphasis

---

# 15. Performance Trajectory

The main dashboard visualization should show performance movement over time.

Example:

```text
PERFORMANCE OVER TIME

100 ───────────────────────── GOOD
 90 ┄ ┄ ┄ ┄ ┄ ┄ ┄ ┄ ┄ ┄ ┄ ┄
 75                 ╭──────────
 50 ───────────────╯
 25
  0 ─────────────────────────
       Jul 19      Aug 18
```

Controls:

```text
Metric
[ Performance ▼ ]

Range
[ 30 Days ▼ ]
```

Supported ranges:

```text
7D
30D
ALL
```

---

# 16. Core Web Vitals

The following metrics are required:

```text
LCP
CLS
TBT
INP
TTFB
FCP
```

Do not convert these values into arbitrary 0-100 scores.

Display the real units.

Example:

```text
CORE WEB VITALS

LCP       1.82s      GOOD
CLS       0.031      GOOD
INP       142ms      GOOD
TBT       104ms      GOOD
TTFB      281ms      GOOD
FCP       1.14s      GOOD
```

Each metric may include a tiny sparkline.

---

# 17. Monitored Sites

The PRD requires URL management and a dashboard list of monitored URLs.

Desktop should use a data table rather than forcing every URL into a large card.

Columns:

```text
SITE
HEALTH
PERFORMANCE
LAST CHECKED
STATUS
ACTIONS
```

Example:

```text
example.com
94
GOOD
4 min ago
Healthy
[ Check Now ]

client-a.com
87
NEEDS IMPROVEMENT
12 min ago
Watch
[ Check Now ]

portfolio.com
76
POOR
38 min ago
Needs Attention
[ Check Now ]
```

The table should support:

- click to detail
- check now
- contextual actions
- active/inactive status
- last audit state

---

# 18. Add Monitor

Route:

```text
/urls/new
```

The form must support:

```text
Label
URL
Check Interval
```

The form should visually communicate that the first audit can be triggered after creation.

Layout:

```text
NEW MONITOR

What should we watch?

URL
[ https://example.com ]

NAME
[ Client Website ]

MONITORING INTERVAL
[ Every day ▼ ]

Your first audit will run immediately.

[ ADD MONITOR ↗ ]
```

Labels always appear above inputs.

Helper text appears below when useful.

Errors appear inline below the relevant field.

---

# 19. URL Detail

Route:

```text
/urls/:id
```

Purpose:

Provide a focused overview of one monitored website.

Required actions:

```text
Check Now
Edit Monitor
Delete Monitor
View History
```

Display:

```text
example.com

Production Website

HEALTH
94

Last checked
18 Aug 2026 · 19:18
```

Then show:

```text
Performance
Accessibility
Best Practices
SEO
```

and the most recent Core Web Vitals.

---

# 20. Audit State System

The audit lifecycle is:

```text
PENDING
   ↓
RUNNING
   ↓
DONE
```

Failure path:

```text
RUNNING
   ↓
FAILED
```

Do not use only a generic spinner.

---

## Pending

Display:

```text
AUDIT QUEUED

Waiting for audit worker...
```

Use a skeleton matching the final layout.

---

## Running

Display:

```text
ANALYZING WEBSITE

example.com

Fetching page
Running Lighthouse
Evaluating metrics
Building result

00:07.42
```

The interface may use:

- animated progress line
- subtle pulse
- metric placeholders
- status transition

Do not fake a deterministic percentage unless the backend actually provides progress.

---

## Done

Display:

```text
AUDIT COMPLETE

94
GOOD

Performance       94
Accessibility     98
Best Practices    91
SEO               97
```

---

## Failed

Display:

```text
AUDIT FAILED

We couldn't complete this audit.

[ Retry Audit ]
```

Show the actual error message where appropriate.

---

# 21. Audit History

Route:

```text
/urls/:urlId/history
```

Purpose:

Help the user understand change over time.

Primary concept:

## Drift

The page should answer:

> Is this website getting better or worse?

Required controls:

```text
7 Days
30 Days
All
```

Primary visualization:

```text
Score trajectory
```

Secondary:

```text
Audit run table
```

Table:

```text
DATE
PERFORMANCE
ACCESSIBILITY
BEST PRACTICES
SEO
STATUS
```

Rows are clickable.

---

# 22. Audit Detail

Route:

```text
/audits/:auditId
```

Display:

```text
AUDIT #8F3A

18 AUG 2026
19:21:42

94
HEALTH SCORE
```

Then:

```text
PERFORMANCE        94
ACCESSIBILITY      98
BEST PRACTICES     91
SEO                97
```

Then:

```text
CORE WEB VITALS

LCP
1.82s

CLS
0.031

INP
142ms

TBT
104ms

TTFB
281ms

FCP
1.14s
```

Optional raw JSON / Lighthouse recommendations should be progressive disclosure.

Never show raw JSON by default.

---

# 23. Baseline and Delta

This is a core brand interaction.

Every important metric should answer:

```text
CURRENT
BASELINE
DELTA
```

Example:

```text
PERFORMANCE

94

Baseline       87
Current        94
Delta          +7
```

For degradation:

```text
PERFORMANCE

76

Baseline       91
Current        76
Delta          -15

NEEDS ATTENTION
```

Use visual emphasis for the direction of change.

---

# 24. Status Language

Use concise status vocabulary.

```text
GOOD
WATCH
NEEDS IMPROVEMENT
POOR
PENDING
RUNNING
COMPLETE
FAILED
```

Avoid:

```text
Awesome!!!
Amazing!!!
Congratulations!!!
Wow!
```

The product should sound analytical, not gamified.

---

# 25. Components

Initial design system components:

```text
BaseButton
BaseInput
BaseSelect
BaseCard
BaseTable
BaseBadge
BaseModal
BaseTooltip
BaseSkeleton

ScoreDisplay
ScoreBadge
ScoreDelta
ScoreThreshold
HealthSummary

AuditStatusIndicator
AuditProgress
AuditResult

MetricRow
MetricValue
MetricStatus
MetricSparkline

ScoreHistoryChart
CoreWebVitalsChart
TrajectoryChart

MonitorTable
MonitorRow
MonitorStatus

PageHeader
SectionHeader
EmptyState
ErrorState
LoadingState
```

Components must be composable.

Do not create one-off components for every page unless necessary.

---

# 26. Card Philosophy

Cards are allowed, but card usage must communicate hierarchy.

Use cards for:

- major summary areas
- elevated actions
- isolated visualizations
- important status blocks

Do not wrap every component inside a card.

Bad:

```text
┌──────────┐
│ score    │
└──────────┘

┌──────────┐
│ metric   │
└──────────┘

┌──────────┐
│ metric   │
└──────────┘
```

Preferred:

```text
SECTION
──────────────────────────────

94

Performance
Accessibility
Best Practices
SEO

──────────────────────────────
```

Use structural borders and whitespace to group information.

---

# 27. Borders and Radius

Borders:

```text
1px solid #28302B
```

Radius:

```text
Small controls       8px
Inputs               8px
Panels               10-12px
Large surfaces       12-16px
```

Avoid excessive pill-shaped containers.

Pills are reserved for:

- status
- compact filters
- tags

---

# 28. Buttons

Primary:

```text
[ + Add Monitor ]
```

Secondary:

```text
[ Check Now ]
```

Danger:

```text
[ Delete Monitor ]
```

Primary button uses Signal Green sparingly.

Do not make every button green.

Button interaction:

```text
hover  → subtle surface change
active → translateY(-1px) or scale(0.98)
focus  → visible accessible ring
```

---

# 29. Iconography

Use a consistent icon library.

Preferred order:

1. Phosphor
2. HugeIcons
3. Radix
4. Tabler

Do not hand-draw random SVG icons.

Icons must communicate function.

Do not use icons merely to decorate headings.

---

# 30. Charts

Charts must prioritize readability over decoration.

Use:

- thin lines
- subtle grid
- clear axis labels
- visible hover state
- meaningful tooltip
- semantic thresholds

Avoid:

- excessive gradients
- 3D charts
- pie charts for scores
- decorative glow
- giant filled areas

Chart animation should be short and subtle.

---

# 31. Loading States

Every asynchronous section must have a meaningful loading state.

Do not use:

```text
Loading...
```

Use skeleton structures matching the final content.

For audit execution, use the specialized AuditProgress component.

---

# 32. Empty States

When there are no monitored URLs:

```text
NO MONITORS YET

Add your first website to establish a performance baseline.

[ + Add Monitor ]
```

Avoid giant illustrations.

Use typography and subtle measurement graphics instead.

---

# 33. Error States

Errors must be actionable.

Example:

```text
AUDIT FAILED

We couldn't complete the PageSpeed audit.

RATE_LIMITED

Try again in a few minutes.

[ Retry ]
```

Never hide errors behind toast notifications only.

---

# 34. Responsive Behavior

## Desktop

Primary experience.

```text
Sidebar + multi-column data layout
```

## Tablet

```text
Collapsed navigation
Two-column metrics where appropriate
Charts remain full width
```

## Mobile

```text
Top navigation
Single-column sections
Horizontal metric scrolling only where necessary
Tables become stacked rows
```

Never simply shrink desktop UI until it becomes unreadable.

---

# 35. Accessibility

Minimum requirements:

- keyboard navigable controls
- visible focus states
- semantic HTML
- sufficient contrast
- accessible labels
- status announcements for audit state changes
- charts must expose textual summaries
- color must never be the only indicator

Example:

Do not rely only on:

```text
green = good
red = bad
```

Also display:

```text
GOOD
POOR
```

---

# 36. Motion Rules

Motion should use transform and opacity where possible.

Preferred transitions:

```text
150-200ms
```

Major page transition:

```text
250-400ms
```

Audit state transition:

```text
300-500ms
```

Chart entrance:

```text
500-800ms
```

No animation should block interaction.

Respect:

```text
prefers-reduced-motion
```

When reduced motion is enabled:

- disable decorative transitions
- remove chart entrance animation
- preserve state clarity

---

# 37. Micro-interactions

Important interactions:

### Check Now

```text
idle
  ↓
pressed
  ↓
queued
  ↓
running
  ↓
complete
```

### Score Update

Old score:

```text
87
```

New score:

```text
94
```

Use a subtle numeric transition.

### Monitor Status

```text
Active
Inactive
```

The status indicator should visually change without excessive animation.

---

# 38. Data Formatting

Scores:

```text
94
```

Percentages:

```text
+6.4%
```

Milliseconds:

```text
142ms
```

Seconds:

```text
1.82s
```

CLS:

```text
0.031
```

Timestamps:

```text
18 Aug 2026 · 19:21
```

Relative time:

```text
4 min ago
```

Technical identifiers should use Geist Mono.

---

# 39. Data Integrity Rules

The UI must never invent data.

If a metric is unavailable:

```text
—
```

If an audit is pending:

```text
PENDING
```

If an audit fails:

```text
FAILED
```

Do not display fake scores.

Do not simulate progress percentages that are not supplied by the backend.

Do not fabricate recommendations.

---

# 40. Backend Contract Awareness

The frontend must respect the existing API contract.

URLs:

```text
POST   /api/v1/urls
GET    /api/v1/urls
GET    /api/v1/urls/:id
PUT    /api/v1/urls/:id
DELETE /api/v1/urls/:id
```

Audits:

```text
POST   /api/v1/urls/:url_id/audits
GET    /api/v1/urls/:url_id/audits
GET    /api/v1/audits/:id
```

Health:

```text
GET /health
```

The frontend must not invent additional backend endpoints unless the requirement is explicitly added to the project.

---

# 41. Route Architecture

Required routes:

```text
/
```

Overview dashboard.

```text
/urls/new
```

Create monitor.

```text
/urls/:id
```

Monitor detail.

```text
/urls/:urlId/history
```

Historical audit view.

```text
/audits/:auditId
```

Individual audit detail.

---

# 42. Information Architecture

```text
BASELINE
│
├── Overview
│
├── Monitors
│   ├── Monitor Detail
│   ├── Add Monitor
│   └── Edit Monitor
│
├── Activity
│   └── Audit Activity
│
└── Settings
```

Monitor Detail:

```text
Monitor
│
├── Current Health
├── Lighthouse Scores
├── Core Web Vitals
├── Performance Trajectory
└── Audit History
```

Audit Detail:

```text
Audit
│
├── Health Score
├── Lighthouse Scores
├── Core Web Vitals
├── Metadata
└── Raw Lighthouse Data
```

---

# 43. Dashboard Visual Composition

Preferred composition:

```text
┌───────────────┬───────────────────────────────────────────┐
│               │                                           │
│ SITE HEALTH   │ Performance / Accessibility / BP / SEO   │
│               │                                           │
├───────────────┴───────────────────────────┬───────────────┤
│                                           │               │
│ Performance Over Time                     │ Core Web      │
│                                           │ Vitals        │
│                                           │               │
├───────────────────────────────────────────┴───────────────┤
│                                                           │
│ Monitored Sites                                           │
│                                                           │
└───────────────────────────────────────────────────────────┘
```

This composition should be implemented responsively rather than literally fixed.

---

# 44. Anti-Slop Rules

Never generate:

- purple gradients
- generic AI landing page gradients
- excessive glassmorphism
- giant centered SaaS hero
- floating dashboard mockups as the primary visual
- excessive rounded cards
- rainbow metric cards
- huge decorative blobs
- random 3D illustrations
- generic stock photos
- unnecessary illustrations
- excessive shadows
- excessive icon decoration
- fake terminal windows
- fake hacker UI
- cyberpunk neon effects
- "AI-powered" visual tropes
- decorative dots with no semantic purpose
- meaningless section numbers

---

# 45. Content Rules

Prefer concise technical language.

Good:

```text
Performance improved by 6.4% over the last 7 days.
```

Bad:

```text
Your website is absolutely crushing it! 🚀
```

Good:

```text
Audit completed in 12.4s.
```

Bad:

```text
Amazing! Your audit was super successful!
```

---

# 46. Design-to-Requirement Mapping

| PRD Requirement             | UI Representation        |
| --------------------------- | ------------------------ |
| URL monitoring              | Monitors + Monitor Table |
| Add URL                     | Add Monitor page         |
| Update interval             | Monitor settings         |
| Active/inactive             | Monitor status           |
| Manual audit                | Check Now                |
| Async audit                 | Audit progress state     |
| Pending/running/done/failed | Audit Status             |
| Performance score           | Score Display            |
| Accessibility score         | Score Display            |
| Best Practices score        | Score Display            |
| SEO score                   | Score Display            |
| LCP                         | Core Web Vitals          |
| CLS                         | Core Web Vitals          |
| TBT                         | Core Web Vitals          |
| INP                         | Core Web Vitals          |
| TTFB                        | Core Web Vitals          |
| FCP                         | Core Web Vitals          |
| Historical audits           | Audit History            |
| 7D / 30D / All              | History filter           |
| Score trends                | Trajectory Chart         |
| Audit runs table            | History table            |
| Individual audit            | Audit Detail             |
| Raw Lighthouse response     | Progressive disclosure   |
| System health               | Application shell status |

---

# 47. Implementation Priority

The frontend must be implemented in this order:

```text
1. Application shell
2. Navigation
3. Dashboard structure
4. Monitor management
5. Audit state system
6. Score system
7. Responsive behavior
8. Historical visualization
9. Audit detail
10. Motion polish
11. Accessibility refinement
12. Final visual QA
```

Do not start with decorative polish before the information architecture is correct.

---

# 48. Definition of Done

The design is considered complete only when:

- every PRD route is represented
- every required metric has a visual representation
- every audit state has a visual state
- loading, empty, error, and success states exist
- dashboard works with zero monitors
- dashboard works with multiple monitors
- long URLs do not break layout
- scores remain readable at mobile widths
- charts remain readable at mobile widths
- keyboard navigation works
- reduced motion is respected
- visual hierarchy remains clear without color
- no generic dashboard patterns dominate the UI
- no invented backend functionality is required
- the interface feels like one coherent product

---

# 49. Final Design Principle

When deciding between two visual solutions, prefer the one that makes the user understand:

```text
WHAT IS MY CURRENT STATE?
        ↓
WHAT CHANGED?
        ↓
WHY DID IT CHANGE?
        ↓
WHAT SHOULD I CHECK NEXT?
```

Baseline is not a dashboard for displaying numbers.

It is an instrument for understanding **website health over time**.

---

# Baseline Frontend Implementation Prompts

## Global Instruction

Before starting any frontend implementation:

1. Read `DESIGN.md` completely.
2. Read the existing project structure.
3. Read `package.json` before importing any third-party library.
4. Preserve the existing backend API contract.
5. Do not invent backend endpoints.
6. Do not change backend architecture while implementing frontend.
7. Treat `DESIGN.md` as the visual source of truth.
8. Use the existing Vue 3 + TypeScript + Pinia + Vue Router + Tailwind stack.
9. Use Tailwind CSS v4 conventions already present in the project.
10. Follow the project's Taste Skill configuration:

```text
DESIGN_VARIANCE = 7
MOTION_INTENSITY = 5
VISUAL_DENSITY = 6
```

11. Do not replace the design direction with a generic SaaS dashboard.
12. Do not introduce purple gradients, excessive glassmorphism, neon cyberpunk effects, generic card grids, or decorative elements without functional meaning.
13. Do not use fake data when real API data is available.
14. Preserve loading, empty, error, pending, running, done, and failed states.
15. Every implementation must remain responsive.

---

# STEP 6 — Frontend Base / Application Shell / Monitor Management

## Objective

Implement the functional frontend foundation for Baseline.

The goal of Step 6 is not to create the final visual polish.

The goal is to establish:

- application shell
- navigation
- dashboard structure
- monitor management
- API integration
- state management
- audit triggering
- audit polling
- responsive foundation

The implementation must follow `DESIGN.md`.

---

## Existing Product Contract

The backend already exposes:

```text
POST   /api/v1/urls
GET    /api/v1/urls
GET    /api/v1/urls/:id
PUT    /api/v1/urls/:id
DELETE /api/v1/urls/:id

POST   /api/v1/urls/:url_id/audits
GET    /api/v1/urls/:url_id/audits
GET    /api/v1/audits/:id

GET    /health
```

Do not change these endpoints.

---

## Required Frontend Structure

Implement:

```text
src/
├── api/
│   ├── client.ts
│   ├── urls.ts
│   └── audits.ts
│
├── components/
│   ├── layout/
│   ├── monitor/
│   ├── score/
│   ├── audit/
│   └── ui/
│
├── pages/
│   ├── DashboardPage.vue
│   ├── AddUrlPage.vue
│   └── UrlDetailPage.vue
│
├── stores/
│   ├── urlStore.ts
│   └── auditStore.ts
│
├── types/
│   └── index.ts
│
└── router/
```

Use the existing project conventions if they differ slightly.

Do not reorganize unrelated backend code.

---

## Application Shell

Create the Baseline application shell.

Desktop:

```text
Sidebar
+
Main content
```

Navigation:

```text
Overview
Monitors
Activity
Settings
```

Only implement routes that are currently required by the PRD.

Do not build fake Settings functionality if no backend behavior exists.

Navigation items without implemented functionality should not pretend to be fully functional.

---

## Dashboard

Route:

```text
/
```

The dashboard must display:

1. Site health summary
2. Four Lighthouse scores
3. Monitored URLs
4. Last audit information
5. Check Now action

Required score categories:

```text
Performance
Accessibility
Best Practices
SEO
```

Use real API data.

If no monitors exist:

```text
NO MONITORS YET

Add your first website to establish a performance baseline.

[ + Add Monitor ]
```

Do not use fake demo data as a substitute for the empty state.

---

## Monitor Table

The desktop dashboard should use a structured monitored-sites table.

Required information:

```text
Site
Health
Performance
Last Checked
Status
Actions
```

Each row must provide:

```text
Check Now
View Detail
```

Do not put every row into an oversized card.

---

## Add Monitor

Route:

```text
/urls/new
```

Fields:

```text
Label
URL
Check Interval
```

Validation:

- URL must be valid HTTP or HTTPS
- label maximum 100 characters
- required fields must be enforced
- errors must appear inline

After successful creation:

```text
navigate to monitor detail
```

Do not invent a backend response field that does not exist.

---

## URL Detail

Route:

```text
/urls/:id
```

Display:

```text
URL
Label
Active state
Check interval
Last audit
Current scores
```

Actions:

```text
Check Now
Edit
Delete
View History
```

Historical functionality will be fully implemented in Step 7.

---

## Audit Trigger

When the user clicks:

```text
Check Now
```

call:

```text
POST /api/v1/urls/:url_id/audits
```

The backend returns:

```text
status = pending
```

The UI must immediately transition to the pending state.

Then poll:

```text
GET /api/v1/audits/:id
```

every 3 seconds.

Stop polling when:

```text
done
```

or:

```text
failed
```

Never poll indefinitely.

Implement cleanup when:

- component unmounts
- request completes
- request fails
- user navigates away

---

## Audit UI States

Implement all four states:

```text
PENDING
RUNNING
DONE
FAILED
```

Pending and running should not use a generic spinner.

Use the AuditProgress design described in `DESIGN.md`.

---

## Score Components

Create reusable components:

```text
ScoreDisplay
ScoreBadge
ScoreDelta
ScoreThreshold
```

The existing PRD semantics remain:

```text
< 50      POOR
50-89     NEEDS IMPROVEMENT
90+       GOOD
```

Do not communicate state through color alone.

---

## Loading

Implement skeleton loading for:

- dashboard
- monitor list
- monitor detail
- audit result

Skeletons must match the actual content geometry.

---

## Error Handling

Handle:

```text
network error
HTTP 400
HTTP 404
HTTP 429
HTTP 500
audit failed
```

Show actionable inline error messages.

Do not rely exclusively on toast notifications.

---

## Responsive Requirements

Desktop:

```text
sidebar + data layout
```

Tablet:

```text
collapsed navigation
two-column content where useful
```

Mobile:

```text
top navigation
single-column content
stacked monitor rows
```

Long URLs must never break the layout.

---

## Step 6 Verification

Run:

```bash
cd frontend
npm run type-check
npm run build
```

Then manually verify:

```text
[ ] Empty dashboard works
[ ] Add monitor works
[ ] Monitor list works
[ ] Monitor detail works
[ ] Check Now works
[ ] Pending state works
[ ] Running state works
[ ] Done state works
[ ] Failed state works
[ ] Delete monitor works
[ ] Responsive layout works
[ ] Keyboard navigation works
```

Do not proceed to Step 7 if Step 6 has broken type-checking or build errors.

---

# STEP 7 — Historical Intelligence / Charts / Audit Detail

## Objective

Transform Baseline from a URL checker into a historical observability tool.

This step is where the central product concept:

```text
BASELINE → DRIFT → IMPROVEMENT
```

becomes visible.

---

## Required Pages

Implement:

```text
/urls/:urlId/history
/audits/:auditId
```

---

## Audit History

Display:

```text
Performance trajectory
Accessibility trajectory
Best Practices trajectory
SEO trajectory
```

Filters:

```text
7D
30D
ALL
```

The primary chart must use the actual audit history returned by the API.

Do not fabricate history.

---

## Score History Chart

Create:

```text
ScoreHistoryChart.vue
```

Requirements:

```text
X axis = time
Y axis = 0-100
```

Series:

```text
Performance
Accessibility
Best Practices
SEO
```

The four series must remain visually distinguishable without relying entirely on four saturated colors.

Use:

- line style
- label
- active-series emphasis
- subtle neutral differentiation
- Signal Green for selected/highlighted series

Thresholds:

```text
50 = poor threshold
90 = good threshold
```

Threshold lines must be subtle.

---

## Core Web Vitals Chart

Create:

```text
CoreWebVitalsChart.vue
```

Display:

```text
LCP
CLS
TBT
INP
TTFB
FCP
```

Do not normalize these values into the score chart.

Preserve their real units.

---

## Audit History Table

Columns:

```text
Date
Performance
Accessibility
Best Practices
SEO
Status
```

Rows are clickable.

Clicking a row navigates to:

```text
/audits/:auditId
```

---

## Audit Detail

Display:

```text
Audit ID
Timestamp
Source
Strategy
Status
```

Then:

```text
Performance
Accessibility
Best Practices
SEO
```

Then:

```text
LCP
CLS
TBT
INP
TTFB
FCP
```

---

## Raw JSON

Raw Lighthouse JSON must be progressive disclosure.

Default:

```text
[ View Raw Audit Data ]
```

When opened:

```text
JSON viewer
```

Do not expose a huge JSON blob by default.

---

## Drift Visualization

Introduce the concept of:

```text
Baseline
Current
Delta
```

Example:

```text
BASELINE       87
CURRENT        94
DELTA          +7
```

For negative movement:

```text
BASELINE       91
CURRENT        76
DELTA          -15
```

Use Signal Green for improvement and semantic warning/error only when deterioration requires attention.

---

## Chart UX

Charts must support:

- hover
- tooltip
- accessible textual summary
- responsive resizing
- empty data state
- loading state

If there is insufficient history:

```text
NOT ENOUGH HISTORY

Run more audits to establish a meaningful trajectory.
```

Do not draw fake lines.

---

## Step 7 Verification

Run:

```bash
cd frontend
npm run type-check
npm run build
```

Verify:

```text
[ ] 7D filter works
[ ] 30D filter works
[ ] ALL filter works
[ ] Historical data is real
[ ] Four score series render correctly
[ ] Core Web Vitals render correctly
[ ] Audit table works
[ ] Audit detail works
[ ] Raw JSON disclosure works
[ ] Empty history works
[ ] Mobile chart layout works
[ ] Tooltips are readable
[ ] Keyboard accessibility works
```

---

# STEP 8 — Docker Integration / Final Polish / Design QA

## Objective

Step 8 is not a redesign.

It is the final integration and visual quality pass.

The application must remain faithful to `DESIGN.md`.

---

## Docker Integration

Verify:

```bash
docker compose build
docker compose up -d
```

Verify:

```text
/health
/api/v1/urls
```

The frontend must correctly communicate with the backend through the configured Nginx proxy.

---

## Environment Configuration

Ensure:

```text
DATABASE_URL
PSI_API_KEY
APP_PORT
ALLOWED_ORIGINS
```

are correctly configured.

Never expose:

```text
PSI_API_KEY
```

in frontend code.

---

## Final UI Audit

Audit every page:

```text
/
 /urls/new
 /urls/:id
 /urls/:urlId/history
 /audits/:auditId
```

Check:

### Visual hierarchy

- page title is immediately identifiable
- primary action is obvious
- score hierarchy is clear
- historical trend is understandable

### Spacing

- no accidental cramped areas
- no excessive empty gaps
- consistent section rhythm

### Typography

- hierarchy is consistent
- technical values use Geist Mono
- labels remain readable
- no unnecessary uppercase text

### Color

- Signal Green remains the primary accent
- semantic colors remain semantic
- no random accent colors
- no gradient pollution

### Components

- buttons are consistent
- inputs are consistent
- status labels are consistent
- score displays are consistent

---

# Final Interaction Audit

Test:

```text
Add Monitor
    ↓
Monitor Created
    ↓
Trigger Audit
    ↓
Pending
    ↓
Running
    ↓
Done
    ↓
Score Updated
    ↓
Historical Record Created
    ↓
History Updated
```

Failure path:

```text
Trigger Audit
    ↓
Running
    ↓
Failed
    ↓
Actionable Error
    ↓
Retry
```

---

# Final Responsive Audit

Test:

```text
1440px+
1280px
1024px
768px
390px
375px
```

Pay particular attention to:

- long URLs
- score values
- chart labels
- table overflow
- sidebar collapse
- action buttons
- audit status
- form validation

---

# Final Accessibility Audit

Verify:

```text
keyboard navigation
focus visibility
semantic headings
form labels
aria labels where necessary
status announcements
reduced motion
color-independent status
chart textual summaries
```

---

# Final Taste Skill Pre-flight

Before considering the frontend complete, verify:

```text
[ ] DESIGN_VARIANCE = 7 is respected
[ ] MOTION_INTENSITY = 5 is respected
[ ] VISUAL_DENSITY = 6 is respected
[ ] No generic SaaS dashboard composition
[ ] No excessive card containers
[ ] No purple gradients
[ ] No neon cyberpunk styling
[ ] No fake decorative statistics
[ ] No meaningless decorative elements
[ ] No giant centered hero pattern
[ ] No fake data in production states
[ ] Loading states are designed
[ ] Empty states are designed
[ ] Error states are designed
[ ] Audit states are designed
[ ] Mobile behavior is intentional
```

---

# Final Product Test

The completed interface should communicate the following within the first few seconds:

```text
What websites am I monitoring?
        ↓
How healthy are they?
        ↓
What changed?
        ↓
Is performance improving or drifting?
        ↓
What should I inspect?
```

If the interface cannot answer those questions clearly, revise the hierarchy before adding decorative polish.

---

# Final Command

Do not treat this as a generic frontend implementation.

Treat `DESIGN.md` as a binding product design contract.

The backend PRD defines what Baseline can do.

`DESIGN.md` defines how Baseline communicates those capabilities.

The final frontend must satisfy both simultaneously.

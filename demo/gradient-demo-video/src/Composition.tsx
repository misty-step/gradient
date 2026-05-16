import React from "react";
import {
  AbsoluteFill,
  Easing,
  interpolate,
  Sequence,
  spring,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";

const c = {
  ink: "#101828",
  muted: "#667085",
  paper: "#f4f7fb",
  white: "#ffffff",
  line: "#d6deea",
  blue: "#2563eb",
  green: "#20815d",
  amber: "#b7791f",
  red: "#b42318",
  violet: "#6d28d9",
};

const run = {
  work: "010-demo-real-workflow-report",
  profile: "solo-frontier",
  harness: "harness-gradient-self-0.1.0",
  fleet: "run-010-demo-real-workflow-report-20260515t193138z",
  context: "context-010-demo-real-workflow-report-20260515t193138z",
  evidence: "evidence-010-demo-real-workflow-report-20260515t193138z",
  policy: "policy-010-demo-real-workflow-report-20260515t193138z",
  feedback: "feedback-010-demo-real-workflow-report-20260515t193138z",
};

const lifecycle = [
  { label: "Intent", detail: "work item", color: c.blue },
  { label: "Work Graph", detail: "backlog.d", color: c.blue },
  { label: "Fleet Run", detail: "codex-local", color: c.violet },
  { label: "Evidence", detail: "artifact packet", color: c.green },
  { label: "Policy/Eval", detail: "verdict + benchmark", color: c.amber },
  { label: "Feedback", detail: "next eval route", color: c.red },
];

const commandFlow = [
  "$ gradient resolve",
  "resolved harness: .gradient/harness/resolution.json",
  "$ gradient validate",
  "gradient validation passed",
  "$ gradient capture backlog.d/010-demo-real-workflow-report.md",
  "captured evidence: .gradient/evidence/evidence-010-....json",
  "policy verdict: pass",
  "$ gradient eval",
  "gradient evals passed",
  "$ gradient report --latest",
];

const artifactRows = [
  ["Work", "backlog.d/010-demo-real-workflow-report.md"],
  ["Harness", ".gradient/harness/resolution.json"],
  ["Fleet", `.gradient/runs/${run.fleet}/run.json`],
  ["Context", `.gradient/context/${run.context}.json`],
  ["Evidence", `.gradient/evidence/${run.evidence}.json`],
  ["Policy", `.gradient/policy/${run.policy}.json`],
  ["Feedback", `.gradient/feedback/${run.feedback}.json`],
];

const fade = (frame: number, start: number, end: number) =>
  interpolate(frame, [start, end], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: Easing.bezier(0.16, 1, 0.3, 1),
  });

const y = (frame: number, start: number, end: number, distance = 26) =>
  interpolate(frame, [start, end], [distance, 0], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: Easing.bezier(0.16, 1, 0.3, 1),
  });

const Shell: React.FC<{ children: React.ReactNode }> = ({ children }) => (
  <AbsoluteFill style={{ backgroundColor: c.paper, color: c.ink }}>
    <div
      style={{
        position: "absolute",
        inset: 0,
        background:
          "linear-gradient(120deg, rgba(37,99,235,0.08), rgba(32,129,93,0.08) 48%, rgba(183,121,31,0.08))",
      }}
    />
    <div
      style={{
        position: "absolute",
        top: 46,
        left: 70,
        right: 70,
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between",
        fontFamily: "Inter, Arial, sans-serif",
      }}
    >
      <div style={{ display: "flex", alignItems: "center", gap: 14 }}>
        <div
          style={{
            width: 38,
            height: 38,
            borderRadius: 8,
            display: "grid",
            placeItems: "center",
            backgroundColor: c.ink,
            color: c.white,
            fontSize: 22,
            fontWeight: 900,
          }}
        >
          G
        </div>
        <div style={{ fontSize: 26, fontWeight: 900 }}>Gradient</div>
      </div>
      <div style={{ fontSize: 18, color: c.muted }}>reviewable agent work</div>
    </div>
    <div style={{ position: "absolute", inset: "118px 70px 64px 70px" }}>
      {children}
    </div>
  </AbsoluteFill>
);

const Kicker: React.FC<{ children: React.ReactNode }> = ({ children }) => (
  <div
    style={{
      color: c.blue,
      fontSize: 22,
      fontWeight: 950,
      textTransform: "uppercase",
      letterSpacing: 1,
      marginBottom: 16,
    }}
  >
    {children}
  </div>
);

const H1: React.FC<{ children: React.ReactNode; size?: number }> = ({
  children,
  size = 72,
}) => (
  <div
    style={{
      fontSize: size,
      lineHeight: 1,
      fontWeight: 950,
      letterSpacing: 0,
    }}
  >
    {children}
  </div>
);

const Body: React.FC<{ children: React.ReactNode }> = ({ children }) => (
  <div
    style={{
      marginTop: 26,
      maxWidth: 900,
      color: c.muted,
      fontSize: 29,
      lineHeight: 1.32,
      letterSpacing: 0,
    }}
  >
    {children}
  </div>
);

const OverviewScene: React.FC = () => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const scale = spring({ frame, fps, config: { damping: 120, stiffness: 85 } });

  return (
    <Shell>
      <div style={{ display: "grid", gridTemplateColumns: "1fr 0.9fr", gap: 46, height: "100%", alignItems: "center" }}>
        <div>
          <Kicker>Organization adoption</Kicker>
          <div style={{ transform: `scale(${0.94 + scale * 0.06})`, transformOrigin: "left center" }}>
            <H1>Turn agent output into reviewable engineering work.</H1>
          </div>
          <Body>
            Gradient gives a team one local contract for onboarding, harness
            setup, work records, fleet runs, context, evidence, policy, evals,
            and feedback.
          </Body>
        </div>
        <div style={{ display: "grid", gap: 14 }}>
          {lifecycle.map((item, i) => (
            <LifecycleRow key={item.label} item={item} index={i} frame={frame} />
          ))}
        </div>
      </div>
    </Shell>
  );
};

const AdoptionScene: React.FC = () => {
  const frame = useCurrentFrame();
  const items = [
    ["New engineer", "one command initializes the repo"],
    ["Codex-first", "preferred agent surface, not hard-wired"],
    ["Team standard", "profiles and policy packs become the org contract"],
    ["Future adapters", "Orbital for Work, Olympus for Fleet"],
  ];

  return (
    <Shell>
      <Kicker>What adoption looks like</Kicker>
      <H1 size={58}>Start simple locally. Keep the org seams explicit.</H1>
      <div style={{ marginTop: 42, display: "grid", gridTemplateColumns: "1fr 1fr", gap: 22 }}>
        {items.map(([title, detail], i) => (
          <Card key={title} frame={frame} index={i} title={title} detail={detail} />
        ))}
      </div>
    </Shell>
  );
};

const WorkflowScene: React.FC = () => {
  const frame = useCurrentFrame();

  return (
    <Shell>
      <div style={{ display: "grid", gridTemplateColumns: "0.8fr 1.2fr", gap: 36, height: "100%" }}>
        <div>
          <Kicker>Actual run</Kicker>
          <H1 size={56}>This demo is backed by a real Gradient workflow.</H1>
          <Body>
            The work item was captured in this repo, validated, evaluated, and
            converted into a report.
          </Body>
          <div style={{ marginTop: 28 }}>
            <Metric label="work item" value={run.work} />
            <Metric label="profile" value={run.profile} />
            <Metric label="policy" value="pass" tone="green" />
          </div>
        </div>
        <Terminal frame={frame} lines={commandFlow} />
      </div>
    </Shell>
  );
};

const ModuleScene: React.FC = () => {
  const frame = useCurrentFrame();
  const modules = [
    ["Harness", run.harness, "Spellbook-backed skills and Codex-first defaults", c.blue],
    ["Work", "backlog.d/010-demo-real-workflow-report.md", "durable item with acceptance and evidence requirements", c.blue],
    ["Fleet", run.fleet, "local supervised Codex-class run record", c.violet],
    ["Context", run.context, "3 cited repo items pulled into a context bundle", c.green],
    ["Policy", "verdict: pass", "validation gate captured as policy input", c.amber],
    ["Eval", "eval-local-validation-gate: pass", "structural eval included in the verdict", c.red],
  ];

  return (
    <Shell>
      <Kicker>What Gradient used</Kicker>
      <H1 size={56}>Every module leaves an inspectable artifact.</H1>
      <div style={{ marginTop: 34, display: "grid", gridTemplateColumns: "1fr 1fr", gap: 16 }}>
        {modules.map(([title, value, detail, color], i) => (
          <ModuleCard
            key={title}
            frame={frame}
            index={i}
            title={title}
            value={value}
            detail={detail}
            color={color}
          />
        ))}
      </div>
    </Shell>
  );
};

const ReportScene: React.FC = () => {
  const frame = useCurrentFrame();

  return (
    <Shell>
      <div style={{ display: "grid", gridTemplateColumns: "0.74fr 1.26fr", gap: 34 }}>
        <div>
          <Kicker>Gradient report</Kicker>
          <H1 size={54}>One human-readable answer for the team.</H1>
          <Body>
            Novices get a clean status. Advanced engineers can drill into the
            exact files behind every line.
          </Body>
        </div>
        <ReportCard frame={frame} />
      </div>
    </Shell>
  );
};

const CloseScene: React.FC = () => {
  const frame = useCurrentFrame();
  const checks = [
    "Work is durable",
    "Harness is resolved",
    "Fleet run succeeded",
    "Context has citations",
    "Policy passed",
    "Eval passed",
  ];

  return (
    <Shell>
      <Kicker>Why this matters</Kicker>
      <H1 size={60}>The team does not have to trust agent magic.</H1>
      <Body>
        Gradient makes the path from intent to closure visible enough for new
        agentic engineers and rigorous enough for power users.
      </Body>
      <div style={{ marginTop: 42, display: "grid", gridTemplateColumns: "1fr 1fr 1fr", gap: 18 }}>
        {checks.map((check, i) => (
          <div
            key={check}
            style={{
              opacity: fade(frame, 18 + i * 6, 30 + i * 6),
              transform: `translateY(${y(frame, 18 + i * 6, 30 + i * 6)}px)`,
              backgroundColor: c.white,
              border: `1px solid ${c.line}`,
              borderRadius: 14,
              padding: 22,
              fontSize: 25,
              fontWeight: 850,
            }}
          >
            <span style={{ color: c.green, marginRight: 10 }}>✓</span>
            {check}
          </div>
        ))}
      </div>
    </Shell>
  );
};

const LifecycleRow: React.FC<{
  item: { label: string; detail: string; color: string };
  index: number;
  frame: number;
}> = ({ item, index, frame }) => (
  <div
    style={{
      opacity: fade(frame, 12 + index * 6, 24 + index * 6),
      transform: `translateX(${interpolate(fade(frame, 12 + index * 6, 24 + index * 6), [0, 1], [24, 0])}px)`,
      backgroundColor: c.white,
      border: `1px solid ${c.line}`,
      borderLeft: `8px solid ${item.color}`,
      borderRadius: 14,
      padding: "18px 20px",
      display: "grid",
      gridTemplateColumns: "1fr auto",
      alignItems: "center",
      boxShadow: "0 18px 50px rgba(16,24,40,0.08)",
    }}
  >
    <div style={{ fontSize: 27, fontWeight: 900 }}>{item.label}</div>
    <div style={{ color: c.muted, fontSize: 19 }}>{item.detail}</div>
  </div>
);

const Card: React.FC<{
  frame: number;
  index: number;
  title: string;
  detail: string;
}> = ({ frame, index, title, detail }) => (
  <div
    style={{
      opacity: fade(frame, 14 + index * 7, 28 + index * 7),
      transform: `translateY(${y(frame, 14 + index * 7, 28 + index * 7)}px)`,
      backgroundColor: c.white,
      border: `1px solid ${c.line}`,
      borderRadius: 16,
      padding: 28,
      minHeight: 144,
      boxShadow: "0 18px 50px rgba(16,24,40,0.08)",
    }}
  >
    <div style={{ fontSize: 34, fontWeight: 920 }}>{title}</div>
    <div style={{ marginTop: 12, fontSize: 23, color: c.muted }}>{detail}</div>
  </div>
);

const Metric: React.FC<{ label: string; value: string; tone?: "green" }> = ({
  label,
  value,
  tone,
}) => (
  <div
    style={{
      marginTop: 12,
      backgroundColor: c.white,
      border: `1px solid ${c.line}`,
      borderRadius: 12,
      padding: "14px 16px",
      fontFamily: "Inter, Arial, sans-serif",
    }}
  >
    <div style={{ color: c.muted, fontWeight: 800, fontSize: 16, textTransform: "uppercase" }}>
      {label}
    </div>
    <div
      style={{
        marginTop: 4,
        fontFamily: "Menlo, Consolas, monospace",
        color: tone === "green" ? c.green : c.ink,
        fontSize: 18,
        overflowWrap: "anywhere",
      }}
    >
      {value}
    </div>
  </div>
);

const ModuleCard: React.FC<{
  frame: number;
  index: number;
  title: string;
  value: string;
  detail: string;
  color: string;
}> = ({ frame, index, title, value, detail, color }) => (
  <div
    style={{
      opacity: fade(frame, 12 + index * 6, 24 + index * 6),
      transform: `translateY(${y(frame, 12 + index * 6, 24 + index * 6)}px)`,
      backgroundColor: c.white,
      border: `1px solid ${c.line}`,
      borderLeft: `7px solid ${color}`,
      borderRadius: 14,
      padding: 22,
      minHeight: 142,
    }}
  >
    <div style={{ fontSize: 29, fontWeight: 920 }}>{title}</div>
    <div
      style={{
        marginTop: 9,
        fontFamily: "Menlo, Consolas, monospace",
        fontSize: 16,
        color: c.ink,
        overflowWrap: "anywhere",
      }}
    >
      {value}
    </div>
    <div style={{ marginTop: 10, color: c.muted, fontSize: 18, lineHeight: 1.3 }}>
      {detail}
    </div>
  </div>
);

const Terminal: React.FC<{ frame: number; lines: string[] }> = ({ frame, lines }) => (
  <div
    style={{
      backgroundColor: "#0b1020",
      color: "#e5e7eb",
      borderRadius: 18,
      padding: 28,
      fontFamily: "Menlo, Consolas, monospace",
      fontSize: 19,
      lineHeight: 1.42,
      boxShadow: "0 28px 70px rgba(16,24,40,0.2)",
    }}
  >
    <div style={{ display: "flex", gap: 8, marginBottom: 20 }}>
      <span style={dot("#ff5f57")} />
      <span style={dot("#ffbd2e")} />
      <span style={dot("#28c840")} />
    </div>
    {lines.map((line, i) => (
      <div
        key={`${line}-${i}`}
        style={{
          minHeight: 27,
          opacity: fade(frame, 8 + i * 5, 18 + i * 5),
          color: line.startsWith("$")
            ? "#93c5fd"
            : line.includes("pass") || line.includes("ok") || line.includes("succeeded")
              ? "#86efac"
              : "#e5e7eb",
          overflowWrap: "anywhere",
        }}
      >
        {line}
      </div>
    ))}
  </div>
);

const ReportCard: React.FC<{ frame: number }> = ({ frame }) => (
  <div
    style={{
      backgroundColor: c.white,
      border: `1px solid ${c.line}`,
      borderRadius: 18,
      overflow: "hidden",
      boxShadow: "0 28px 70px rgba(16,24,40,0.14)",
    }}
  >
    <div
      style={{
        padding: "22px 26px",
        backgroundColor: c.ink,
        color: c.white,
        display: "flex",
        justifyContent: "space-between",
        alignItems: "center",
      }}
    >
      <div style={{ fontSize: 28, fontWeight: 920 }}>Gradient Report</div>
      <div
        style={{
          backgroundColor: c.green,
          borderRadius: 999,
          padding: "8px 15px",
          fontSize: 18,
          fontWeight: 900,
        }}
      >
        ready to review
      </div>
    </div>
    <div style={{ padding: 22, display: "grid", gap: 10 }}>
      {artifactRows.map(([label, value], i) => (
        <div
          key={label}
          style={{
            opacity: fade(frame, 10 + i * 5, 20 + i * 5),
            transform: `translateX(${interpolate(fade(frame, 10 + i * 5, 20 + i * 5), [0, 1], [18, 0])}px)`,
            display: "grid",
            gridTemplateColumns: "118px 1fr",
            gap: 14,
            border: `1px solid ${c.line}`,
            backgroundColor: i % 2 === 0 ? "#f2f5f9" : c.white,
            borderRadius: 10,
            padding: "11px 13px",
            fontSize: 16,
          }}
        >
          <div style={{ color: c.muted, fontWeight: 900 }}>{label}</div>
          <div style={{ fontFamily: "Menlo, Consolas, monospace", overflowWrap: "anywhere" }}>
            {value}
          </div>
        </div>
      ))}
    </div>
  </div>
);

const dot = (backgroundColor: string): React.CSSProperties => ({
  width: 13,
  height: 13,
  borderRadius: 999,
  display: "inline-block",
  backgroundColor,
});

export const GradientDemo = () => {
  return (
    <AbsoluteFill>
      <Sequence durationInFrames={180}>
        <OverviewScene />
      </Sequence>
      <Sequence from={180} durationInFrames={180}>
        <AdoptionScene />
      </Sequence>
      <Sequence from={360} durationInFrames={240}>
        <WorkflowScene />
      </Sequence>
      <Sequence from={600} durationInFrames={240}>
        <ModuleScene />
      </Sequence>
      <Sequence from={840} durationInFrames={240}>
        <ReportScene />
      </Sequence>
      <Sequence from={1080} durationInFrames={180}>
        <CloseScene />
      </Sequence>
    </AbsoluteFill>
  );
};

"use client";

import { useEffect, useRef, useState } from "react";
import { Card, Collapse, Stage, Text, type Act } from "@/components/stageshow-kit";
import "./hotword-learning-demo.css";

type State = {
  phase: "recording" | "refining" | "completing" | "inserted" | "editing" | "waiting" | "learned" | "undone";
  transcript: string;
  inserted: boolean;
  hotword: string;
  selection: number;
  noticeHovered: boolean;
};

const initial: State = {
  phase: "recording",
  transcript: "",
  inserted: false,
  hotword: "青南书店",
  selection: 0,
  noticeHovered: false,
};

const poster: State = {
  ...initial,
  phase: "learned",
  inserted: true,
  hotword: "青煵书店",
};

async function playScenario(act: Act<State>, undo: boolean) {
  act.mark("speech");
  await act.wait(450);
  for (const transcript of ["明天", "明天去青南", "明天去青南书店开会"]) {
    await act.set({ transcript });
    await act.wait(420);
  }

  act.mark("thinking");
  await act.set({ phase: "refining" });
  await act.wait(1100);
  await act.set({ phase: "completing", inserted: true });
  await act.wait(350);
  await act.set({ phase: "inserted" });
  await act.wait(500);

  act.mark("edit");
  await act.move("selection-start");
  await act.cursor("ibeam");
  await act.drag("selection-end", (at) => {
    act.put({ selection: Math.max(0, Math.min(1, (act.caret("editor-text", at) - 3) / 4)) });
  }, { duration: 700 });
  await act.wait(400);
  await act.set({ phase: "editing", hotword: "", selection: 0 });
  await act.wait(180);
  await act.type("hotword", "青煵书店", { interval: 180 });
  await act.set({ phase: "waiting" });
  await act.move("rest");
  act.mark("idle");
  await act.wait(1200);

  act.mark("learned");
  await act.set({ phase: "learned" });
  if (undo) {
    await act.wait(1700);
    await act.move("undo");
    await act.set({ noticeHovered: true });
    await act.wait(400);
    await act.click("undo");
    await act.set({ phase: "undone", noticeHovered: false });
    act.mark("undone");
    await act.wait(1600);
  } else {
    await act.wait(4400);
  }
  await act.move("rest");
  await act.wait(350);
  act.mark("reset");
  await act.snap({ ...initial });
  await act.wait(450);
}

async function script(act: Act<State>) {
  await playScenario(act, false);
  await playScenario(act, true);
}

function DictionaryPreview({ open, added }: { open: boolean; added: boolean }) {
  return (
    <Card className="hw-dictionary" pad="small" gap={12} lift data-open={open || undefined} aria-label="词典预览" aria-hidden={!open}>
      <div className="hw-dictionary-heading">
        <span>词典</span>
        <span className="hw-dictionary-filter">自动添加</span>
      </div>
      <div className="hw-dictionary-list">
        <Collapse open={added}>
          <div className="hw-dictionary-word hw-dictionary-word--new" data-word="青煵书店">
            <AutoWordIcon />
            <span>青煵书店</span>
          </div>
        </Collapse>
        <div className="hw-dictionary-word">
          <AutoWordIcon />
          <span>Pipecat</span>
        </div>
      </div>
    </Card>
  );
}

function AutoWordIcon() {
  return (
    <svg className="hw-dictionary-source" viewBox="0 0 12 12" aria-hidden="true" fill="currentColor">
      <path d="M5.71823 .907901C5.89976 .8396 6.10038 .839638 6.28192 .907901L6.37046 .948227 6.44498 .992937C6.60691 1.10627 6.68852 1.2686 6.72727 1.34799C6.78129 1.45875 6.83698 1.60344 6.89383 1.75125L7.52328 3.38798C7.6761 3.78531 7.72279 3.89515 7.7854 3.98324C7.84904 4.0727 7.92737 4.15104 8.01684 4.21468C8.10493 4.2773 8.21474 4.32397 8.61209 4.4768L10.2488 5.10624C10.3968 5.16316 10.5421 5.21872 10.653 5.27281C10.7325 5.31162 10.894 5.39351 11.0071 5.55509L11.0518 5.62961 11.0922 5.71815C11.1718 5.92986 11.158 6.16722 11.0518 6.37039C10.9413 6.58179 10.7438 6.68284 10.653 6.72719C10.5422 6.78126 10.3967 6.83687 10.2488 6.89376L8.61209 7.5232C8.21469 7.67605 8.10494 7.72268 8.01684 7.78533C7.92736 7.84898 7.84903 7.92728 7.7854 8.01677C7.72282 8.10484 7.67606 8.21479 7.52328 8.61202L6.89383 10.2488C6.83695 10.3967 6.78133 10.5421 6.72727 10.6529C6.68285 10.7439 6.58184 10.9413 6.37046 11.0518C6.13832 11.173 5.8618 11.173 5.62968 11.0518C5.41824 10.9413 5.31727 10.7438 5.27288 10.6529C5.21882 10.5421 5.16321 10.3967 5.10632 10.2488L4.47687 8.61202C4.32408 8.21476 4.27735 8.10485 4.21475 8.01677C4.1511 7.92728 4.0728 7.84897 3.98331 7.78533C3.89521 7.72271 3.78552 7.67607 3.38806 7.5232L1.75132 6.89376C1.60346 6.83689 1.45884 6.78124 1.34806 6.72719C1.25738 6.68294 1.059 6.58213 .948301 6.37039C.827116 6.1383 .827142 5.86171 .948301 5.62961L.99301 5.55509C1.10628 5.39329 1.26862 5.31158 1.34806 5.27281C1.45882 5.21878 1.6035 5.1631 1.75132 5.10624L3.38806 4.4768C3.78539 4.32398 3.89522 4.27727 3.98331 4.21468C4.0728 4.15104 4.15109 4.07271 4.21475 3.98324C4.27739 3.89514 4.32403 3.78536 4.47687 3.38798L5.10632 1.75125C5.16315 1.60347 5.21887 1.45875 5.27288 1.34799C5.31714 1.25731 5.41793 1.05892 5.62968 .948227L5.71823 .907901Z" />
    </svg>
  );
}

function LearnedNotice({ visible, undone, hovered, still }: {
  visible: boolean;
  undone: boolean;
  hovered: boolean;
  still: boolean;
}) {
  const [remaining, setRemaining] = useState(1);
  const [dismissed, setDismissed] = useState(false);
  const [acknowledged, setAcknowledged] = useState(false);
  const [pointerInside, setPointerInside] = useState(false);
  const ring = useRef({ remaining: 1, duration: 4000, wasHovered: false });
  const isUndone = undone || acknowledged;
  const isHovered = hovered || pointerInside;

  useEffect(() => {
    if (!visible) {
      ring.current = { remaining: 1, duration: 4000, wasHovered: false };
      setRemaining(1);
      setDismissed(false);
      setAcknowledged(false);
      setPointerInside(false);
    }
  }, [visible]);

  useEffect(() => {
    if (!visible || still || dismissed) return;
    if (isUndone) {
      const timeout = window.setTimeout(() => setDismissed(true), 1600);
      return () => window.clearTimeout(timeout);
    }
    if (isHovered) {
      ring.current.wasHovered = true;
      return;
    }
    if (ring.current.wasHovered) {
      ring.current.duration = 1500;
      ring.current.wasHovered = false;
    }
    const started = performance.now();
    const from = ring.current.remaining;
    const duration = ring.current.duration;
    let frame = 0;
    const tick = () => {
      const elapsed = performance.now() - started;
      const next = from * Math.max(0, 1 - elapsed / duration);
      ring.current.remaining = next;
      ring.current.duration = Math.max(0, duration - elapsed);
      setRemaining(next);
      if (next > 0) frame = requestAnimationFrame(tick);
      else setDismissed(true);
    };
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [visible, still, dismissed, isUndone, isHovered]);

  return (
    <>
    <DictionaryPreview open={visible} added={visible && !isUndone} />
    <div
      className="hw-notice"
      data-open={visible && !dismissed || undefined}
      data-undone={isUndone || undefined}
      data-hovered={isHovered || undefined}
      onPointerEnter={() => setPointerInside(true)}
      onPointerLeave={() => setPointerInside(false)}
      role="status"
    >
      <span className="hw-notice-title">
        {isUndone ? "知道了，不再自动学习：青煵书店" : "“青煵书店”已添加到您的词典"}
      </span>
      {!isUndone && (
        <button className="hw-undo" type="button" data-target="undo" data-cursor="pointer" onClick={() => setAcknowledged(true)}>
          <svg className="hw-undo-ring" viewBox="0 0 18 18" aria-hidden="true">
            <circle className="hw-undo-track" cx="9" cy="9" r="8" />
            <circle className="hw-undo-remaining" cx="9" cy="9" r="8" pathLength="1" strokeDasharray="1" strokeDashoffset={1 - remaining} />
            <path className="hw-undo-arrow" d="M6 8H10Q13 8 13 11Q13 13 10 13M8 6 6 8 8 10" />
          </svg>
          <span>撤销</span>
        </button>
      )}
    </div>
    </>
  );
}

export default function HotwordLearningDemo() {
  const [reducedMotion, setReducedMotion] = useState(false);

  useEffect(() => {
    const preference = window.matchMedia("(prefers-reduced-motion: reduce)");
    const update = () => setReducedMotion(preference.matches);
    update();
    preference.addEventListener("change", update);
    return () => preference.removeEventListener("change", update);
  }, []);

  return (
    <Stage<State>
      width={720}
      height={430}
      compact={{ below: 600, width: 358, height: 390 }}
      initial={initial}
      poster={poster}
      script={script}
      cursor={{ at: "rest", ripple: true }}
      className="hw-demo"
      tokens={{ "--ss-accent": "#111111", "--ss-well": "#f4f3f1" }}
    >
      {(state, _rect, layout) => {
        const compact = layout === "compact";
        const recording = state.phase === "recording";
        const refining = state.phase === "refining" || state.phase === "completing";
        const capsuleVisible = recording || refining;
        const transcriptVisible = !!state.transcript && (recording || state.phase === "refining");
        const documentText = state.inserted ? `明天去${state.hotword}开会` : "";

        return (
          <>
            <section className="hw-editor" aria-hidden>
              <div className="hw-editor-toolbar">
                <span />
                <Text>{compact ? "笔记" : "周二工作笔记"}</Text>
                <span className="hw-editor-save">已保存</span>
              </div>
              <div className="hw-editor-body">
                <div className="hw-editor-line" data-cursor="ibeam">
                  <span className="hw-editor-line-text" data-target="editor-text">{documentText}</span>
                  <span className="hw-editor-caret" data-active={state.phase === "editing" || state.phase === "waiting" || undefined} style={{ left: 48 + state.hotword.length * 16 }} />
                  <span className="hw-selection" style={{ width: state.selection * 64 }} data-selected={state.selection > 0 || undefined} />
                  <span data-target="selection-start" data-cursor="ibeam" className="hw-selection-anchor hw-selection-anchor--start" />
                  <span data-target="selection-end" data-cursor="ibeam" className="hw-selection-anchor hw-selection-anchor--end" />
                </div>
                <div className="hw-editor-filler">
                  <span /><span /><span /><span />
                </div>
              </div>
            </section>

            <div className="hw-floating-stack">
              <LearnedNotice visible={state.phase === "learned" || state.phase === "undone"} undone={state.phase === "undone"} hovered={state.noticeHovered} still={reducedMotion} />

              <div className="hw-transcript" data-open={transcriptVisible || undefined}>
                <span className="hw-transcript-text">{state.transcript}</span>
              </div>

              <div className="hw-capsule" data-state={recording ? "recording" : refining ? "dictating" : "idle"} data-open={capsuleVisible || undefined}>
                <div className="hw-progress" data-open={refining || undefined} data-completing={state.phase === "completing" || undefined}><span /></div>
                <div className="hw-wave" data-open={recording || undefined}>
                  {Array.from({ length: 10 }, (_, index) => (
                    <span key={index} style={{ animationDelay: `${index * 70}ms` }} />
                  ))}
                </div>
                <div className="hw-thinking" data-open={refining || undefined}>
                  <span className="hw-thinking-label">Thinking<span className="hw-thinking-shine" aria-hidden="true">Thinking</span></span>
                </div>
              </div>
            </div>

            <span data-target="rest" style={{ position: "absolute", left: compact ? 322 : 684, top: compact ? 366 : 404 }} />
          </>
        );
      }}
    </Stage>
  );
}

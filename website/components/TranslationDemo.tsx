"use client";

import { Stage, type Act } from "@/components/stageshow-kit";
import "./translation-demo.css";

type State = {
  phase: "empty" | "recording-1" | "recording-2" | "recording-3" | "processing" | "inserted";
};

const stages = ["empty", "recording-1", "recording-2", "recording-3"] as const;
const translatedText = "This is product information. The price is $9, the size is 30, and we offer free returns.";
const poster: State = { phase: "inserted" };

async function script(act: Act<State>) {
  await act.wait(1200);
  await act.set({ phase: "empty" });
  await act.wait(420);
  for (const phase of stages.slice(1)) {
    await act.set({ phase });
    await act.wait(850);
  }
  await act.wait(600);
  await act.set({ phase: "processing" });
  await act.wait(760);
  await act.set({ phase: "inserted" });
  await act.wait(2200);
}

export default function TranslationDemo() {
  return (
    <Stage<State>
      width={750}
      height={500}
      compact={{ below: 600, width: 390, height: 390 }}
      initial={poster}
      poster={poster}
      script={script}
      play="loop"
      className="hw-demo translation-demo"
    >
      {(state) => {
        const recording = state.phase.startsWith("recording-");
        const processing = state.phase === "processing";
        const transcript = state.phase === "recording-1"
          ? "这是产品信息，"
          : state.phase === "recording-2"
            ? "这是产品信息，价格是9美元，"
            : state.phase === "recording-3"
              ? "这是产品信息，价格是9美元，尺寸是30，我们提供免费退货。"
              : "";

        return (
          <>
            <div className="tr-practice" aria-hidden="true">
              <div className="tr-practice-title">翻译</div>
              <div className="tr-input">
                {state.phase === "inserted" ? translatedText : <span className="tr-placeholder" />}
                {state.phase === "inserted" && <span className="tr-caret" />}
              </div>
            </div>
            <div className="hw-floating-stack tr-floating-stack">
              <div className="hw-transcript tr-transcript" data-open={recording && !!transcript || undefined}>
                <span className="hw-transcript-text tr-transcript-text">{transcript}</span>
              </div>
              <div className="tr-mode" data-open={recording || undefined}>
                <span>翻译为</span>
                <span className="tr-target">英语<i><b /><b /></i></span>
              </div>
              <div className="hw-capsule tr-capsule" data-state={processing ? "dictating" : "recording"} data-open={recording || processing || undefined}>
                <span className="hw-progress" data-open={processing || undefined}><span /></span>
                <span className="tr-action tr-cancel"><i /><i /></span>
                <span className="hw-wave" data-open={recording || undefined}>
                  {Array.from({ length: 10 }, (_, index) => <i key={index} style={{ animationDelay: `${index * 70}ms` }} />)}
                </span>
                <span className="hw-thinking" data-open={processing || undefined}>
                  <span className="hw-thinking-label">Thinking<span className="hw-thinking-shine" aria-hidden="true">Thinking</span></span>
                </span>
                <span className="tr-action tr-finish"><i /><i /></span>
              </div>
              <div className="tr-shortcut-note" data-open={recording || processing || undefined}>
                <span>快捷键</span><kbd>Fn</kbd><b>+</b><kbd>⇧</kbd>
              </div>
            </div>
          </>
        );
      }}
    </Stage>
  );
}

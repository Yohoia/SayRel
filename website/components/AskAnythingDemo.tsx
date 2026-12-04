"use client";

import { Stage, type Act } from "@/components/stageshow-kit";
import "./ask-anything-demo.css";

type State = {
  phase: "idle" | "recording-1" | "recording-2" | "recording-3" | "thinking" | "answer";
};

const initial: State = { phase: "idle" };
const poster: State = { phase: "answer" };
const recordings = ["帮我写一封邮件，", "帮我写一封邮件，告诉客户", "帮我写一封邮件，告诉客户项目明天可以交付。"];

async function script(act: Act<State>) {
  await act.wait(1300);
  for (const phase of ["recording-1", "recording-2", "recording-3"] as const) {
    await act.set({ phase });
    await act.wait(650);
  }
  await act.set({ phase: "thinking" });
  await act.wait(1050);
  await act.set({ phase: "answer" });
  await act.wait(3200);
  await act.set(initial);
}

export default function AskAnythingDemo() {
  return (
    <Stage<State>
      width={720}
      height={430}
      compact={{ below: 600, width: 358, height: 390 }}
      initial={initial}
      poster={poster}
      script={script}
      play="loop"
      className="hw-demo ask-demo"
      tokens={{ "--ss-accent": "#111111", "--ss-well": "#f4f3f1" }}
    >
      {(state) => {
        const recording = state.phase.startsWith("recording-");
        const thinking = state.phase === "thinking";
        const answer = state.phase === "answer";
        const transcriptIndex = ["recording-1", "recording-2", "recording-3"].indexOf(state.phase);
        const transcript = transcriptIndex >= 0 ? recordings[transcriptIndex] : "";

        return (
          <>
            <section className="ask-window" aria-hidden="true">
              <div className="ask-window-toolbar"><i /><i /><i /><span>SayRel · 随心问</span></div>
              <div className="ask-thread">
                <div className="ask-question" data-visible={answer || undefined}>
                  <span>你</span>
                  <p>帮我写一封邮件，告诉客户项目明天可以交付。</p>
                </div>
                <div className="ask-response" data-visible={answer || undefined}>
                  <span className="ask-response-mark">S</span>
                  <div>
                    <p>主题：项目交付时间确认</p>
                    <p>您好，项目已完成最后检查，将于明天交付给您。如有问题，欢迎随时联系我。</p>
                    <div className="ask-response-actions"><span>复制</span><span>插入文本</span></div>
                  </div>
                </div>
                <div className="ask-thinking" data-visible={thinking || undefined}>
                  <span className="ask-thinking-dot" /><span>正在整理回答</span>
                </div>
              </div>
            </section>

            <div className="hw-floating-stack ask-floating-stack">
              <div className="hw-transcript ask-transcript" data-open={recording && !!transcript || undefined}>
                <span className="hw-transcript-text">{transcript}</span>
              </div>
              <div className="hw-capsule ask-capsule" data-state={thinking ? "dictating" : "recording"} data-open={recording || thinking || undefined}>
                <div className="hw-progress" data-open={thinking || undefined}><span /></div>
                <div className="hw-wave" data-open={recording || undefined}>
                  {Array.from({ length: 10 }, (_, index) => <span key={index} style={{ animationDelay: `${index * 70}ms` }} />)}
                </div>
                <div className="hw-thinking" data-open={thinking || undefined}>
                  <span className="hw-thinking-label">Thinking<span className="hw-thinking-shine" aria-hidden="true">Thinking</span></span>
                </div>
              </div>
              <div className="ask-shortcut" data-open={recording || thinking || undefined}>
                <span>随心问</span><kbd>Fn</kbd><b>+</b><kbd>Space</kbd>
              </div>
            </div>
          </>
        );
      }}
    </Stage>
  );
}

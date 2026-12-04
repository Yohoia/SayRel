"use client";

import { content } from "@/lib/content";

import Image from "next/image";
import { AudioLines, Globe, PenLine } from "lucide-react";

const topProviders = [
  { name: "Volcengine", icon: "/provider-icons/preset-llm-volcengine.svg" },
  { name: "OpenAI", icon: "/provider-icons/preset-llm-openai.svg" },
  { name: "xAI", icon: "/provider-icons/preset-llm-xai.svg" },
  { name: "Zhipu", icon: "/provider-icons/preset-llm-zhipu.svg" },
  { name: "DeepSeek", icon: "/provider-icons/preset-llm-deepseek.svg" },
  { name: "Qwen", icon: "/provider-icons/preset-llm-qwen.svg" },
  { name: "Kimi", icon: "/provider-icons/preset-llm-kimi.svg" },
  { name: "MiniMax", icon: "/provider-icons/preset-llm-minimax.svg" },
  { name: "SiliconFlow", icon: "/provider-icons/preset-llm-siliconflow.svg" },
  { name: "Xiaomi MiMo", icon: "/provider-icons/preset-llm-mimo.png" },
  { name: "StepFun", icon: "/provider-icons/preset-llm-stepfun.svg" },
  { name: "TokenDance", icon: "/provider-icons/preset-llm-tokendance.svg" },
  { name: "OpenRouter", icon: "/provider-icons/preset-llm-openrouter.svg" },
  { name: "Ollama", icon: "/provider-icons/preset-llm-ollama.svg" },
  { name: "LM Studio", icon: "/provider-icons/preset-llm-lm_studio.svg" },
  { name: "Gemini", icon: "/provider-icons/preset-llm-gemini.svg" },
  { name: "Claude", icon: "/provider-icons/preset-llm-claude.svg" },
  { name: "Azure OpenAI", icon: "/provider-icons/preset-llm-azure_openai.svg" },
];

const bottomProviders = [
  { name: "Alibaba Cloud", icon: "/provider-icons/preset-asr-aliyun_qwen.svg" },
  { name: "StepFun ASR", icon: "/provider-icons/preset-asr-stepfun.svg" },
  { name: "Xiaomi MiMo ASR", icon: "/provider-icons/preset-asr-mimo.png" },
  { name: "Soniox", icon: "/provider-icons/preset-asr-soniox.svg" },
  { name: "ElevenLabs", icon: "/provider-icons/preset-asr-elevenlabs.svg" },
  { name: "OpenAI Realtime", icon: "/provider-icons/preset-asr-openai_realtime.svg" },
  { name: "Volcengine ASR", icon: "/provider-icons/preset-asr-volcengine.svg" },
  { name: "OpenAI Compatible ASR", icon: "/provider-icons/preset-asr-openai.svg" },
  { name: "Tencent Cloud TokenHub", icon: "/provider-icons/preset-llm-tencent_tokenhub.svg" },
  { name: "OpenAI Compatible", icon: "/provider-icons/preset-llm-openai_compatible.svg" },
  { name: "Volcengine Ark Agent/Coding", icon: "/provider-icons/preset-llm-ark_coding.svg" },
  { name: "Custom Transcription", icon: "/provider-icons/preset-asr-audio-chat.svg" },
  { name: "Whisper", icon: "/provider-icons/preset-asr-local-whisper.svg" },
  { name: "Firecrawl", icon: "/provider-icons/search-firecrawl.svg" },
  { name: "Tavily", icon: "/provider-icons/search-tavily.svg" },
];

export default function Privacy() {
  const t = content;
  const badgeIcons = [AudioLines, PenLine, Globe];

  return (
    <section className="flex w-full flex-col items-center px-5 pb-[112px] md:px-10 md:pb-[160px] xl:px-20">
      <div className="w-full max-w-[1440px]">
        <h2 className="mb-16 text-left text-[48px] font-medium leading-[56px] text-ink/50 md:mb-24 md:text-[72px] md:leading-[88px]">
          {t.privacy.eyebrow}
          <span className="text-ink">
            {t.privacy.title}
            <br />
          </span>
        </h2>

        <div className="mb-6 flex h-[228px] flex-col justify-center overflow-hidden rounded-3xl bg-[#f5f5f5] md:mb-6 md:rounded-[32px]">
          <div className="mb-10 md:mb-[50px]">
            <div className="provider-marquee provider-marquee-left">
              <div>
                {[...topProviders, ...topProviders].map((provider, index) => (
                  <div
                    key={`${provider.name}-${index}`}
                    className="flex h-10 w-10 shrink-0 flex-col mx-4 md:mx-6 md:h-[50px] md:w-[50px]"
                  >
                    <Image
                      src={provider.icon}
                      alt={provider.name}
                      width={50}
                      height={50}
                      className="h-10 w-10 object-contain md:h-[50px] md:w-[50px]"
                    />
                  </div>
                ))}
              </div>
            </div>
          </div>

          <div className="provider-marquee provider-marquee-right">
            <div>
              {[...bottomProviders, ...bottomProviders].map((provider, index) => (
                <div
                  key={`${provider.name}-${index}`}
                  className="flex h-10 w-10 shrink-0 flex-col mx-4 md:mx-6 md:h-[50px] md:w-[50px]"
                >
                  <Image
                    src={provider.icon}
                    alt={provider.name}
                    width={50}
                    height={50}
                    className="h-10 w-10 object-contain md:h-[50px] md:w-[50px]"
                  />
                </div>
              ))}
            </div>
          </div>
        </div>

        <div className="flex flex-col gap-6 lg:flex-row lg:items-start lg:justify-between lg:gap-[60px]">
          <p className="max-w-[575px] text-lg leading-[27px] text-ink/50">
            {t.privacy.description}
          </p>

          <div className="flex flex-wrap items-center gap-3 lg:justify-end">
            {t.privacy.badges.map((badge, index) => {
              const Icon = badgeIcons[index % badgeIcons.length];
              return (
                <span
                  key={badge}
                  className="flex h-[50px] items-center justify-center gap-3 rounded-xl bg-[#77777710] px-4 text-lg font-semibold text-ink"
                >
                  <Icon size={20} strokeWidth={1.8} aria-hidden="true" />
                  {badge}
                </span>
              );
            })}
          </div>
        </div>
      </div>
    </section>
  );
}

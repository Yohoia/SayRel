import type { Metadata } from "next";
import Image from "next/image";
import SiteHeader from "@/components/SiteHeader";
import styles from "./log.module.css";

export const metadata: Metadata = {
  title: "SayRel开发日志",
  description: "记录 SayRel 从原生骨架到语音输入产品的开发历程、技术选择与版本进展。",
};

const milestones = [
  {
    date: "2026.11.11",
    version: "产品整理",
    title: "收敛首页与应用结构",
    summary: "整理未使用代码与资源，重排首页入口，让口述、翻译、提问、历史和词典的主要路径更清楚。",
    details: ["梳理 Hub 首页布局与案例入口。", "清理遗留实现，为后续功能迭代收拢代码边界。"],
    links: [{ label: "Go", href: "https://go.dev/", icon: "/log/icons/go.svg" }],
  },
  {
    date: "2026.11.10",
    version: "热词学习",
    title: "接入可撤销的自动词典学习",
    summary: "口述后的编辑修正可交由当前润写模型分析；通过校验的术语写入个人词典，通知支持撤销。",
    details: ["以独立 Swift helper 复用关键文本处理逻辑，并保留 Go 侧的生命周期编排。", "词条与撤销拒绝状态保存在本地；模型分析需要用户明确开启。"],
    links: [
      { label: "LiquidType 源码", href: "https://github.com/LuliYanng/LiquidType", icon: "/log/icons/liquidtype.png" },
    ],
  },
  {
    date: "2026.11.07",
    version: "交互对齐",
    title: "完善上下文读取与词典学习流程",
    summary: "补齐选中文本和目标应用上下文捕获，继续校准悬浮条、翻译、答案卡等桌面交互。",
    details: ["增加输入快照校验与中文编辑边界处理，降低旧快照或组合输入导致的误判。", "逐项记录与参考产品可见行为的差异，不将不可见的云端算法描述为已复刻。"],
    links: [{ label: "Typeless", href: "https://www.typeless.com/", icon: "/log/icons/typeless.png" }],
  },
  {
    date: "2026.11.06",
    version: "联网问答",
    title: "让语音提问获得可追溯的答案",
    summary: "Ask anything 加入联网检索和来源引用，检索服务可分别配置；答案卡保持在其他应用窗口之上。",
    details: ["接入 Firecrawl 与 Tavily 搜索服务，默认关闭并提供连接测试。", "增加静音录音识别和浮层提示，改善录音反馈与答案呈现。"],
    links: [
      { label: "Firecrawl", href: "https://www.firecrawl.dev/", icon: "/log/icons/firecrawl.svg" },
      { label: "Tavily", href: "https://www.tavily.com/", icon: "/log/icons/tavily.svg" },
    ],
  },
  {
    date: "2026.11.05",
    version: "日常工作流",
    title: "补齐历史、引导与本地凭据保护",
    summary: "语音结果开始形成完整工作流：首次设置、交互练习、历史回放与重新处理都进入应用。",
    details: ["历史记录支持音频播放、导出和重新转写；首页加入本地统计与活动热力图。", "服务商 API 凭据迁移到加密 SQLite，采用 AES-256-GCM 保护。"],
    links: [
      { label: "SQLite", href: "https://www.sqlite.org/", icon: "/log/icons/sqlite.svg" },
    ],
  },
  {
    date: "2026.11.04",
    version: "第一条主链路",
    title: "从原生窗口走到可用的语音输入",
    summary: "主窗口、录音状态机、转写与悬浮条接通，形成 SayRel 最初的端到端口述路径。",
    details: ["加入音频采集、麦克风权限、波形反馈与 Swift 原生能力桥接。", "建立服务商配置基础，并按真实桌面应用的使用流程校准主窗口与浮层。"],
    links: [
      { label: "Go", href: "https://go.dev/", icon: "/log/icons/go.svg" },
      { label: "Swift", href: "https://www.swift.org/", icon: "/log/icons/swift.svg" },
    ],
  },
  {
    date: "2026.11.03",
    version: "项目起点",
    title: "搭建 mygo 原生应用骨架",
    summary: "建立 Go 应用入口与 Swift helper 加载路径，开始探索适合 SayRel 的 macOS 原生实现。",
    details: ["确定 Go 承担应用与业务编排，Swift 负责需要系统原生能力的桥接。", "将后续工作拆分为原生能力、录音主链路、界面和模型服务等阶段。"],
    links: [{ label: "Go", href: "https://go.dev/", icon: "/log/icons/go.svg" }],
  },
];

const references = [
  { label: "Go", href: "https://go.dev/", icon: "/log/icons/go.svg" },
  { label: "mygo 原生 UI", href: "https://github.com/Yohoia/mygo", icon: "/log/icons/mygo.svg" },
  { label: "Swift", href: "https://www.swift.org/", icon: "/log/icons/swift.svg" },
  { label: "SQLite", href: "https://www.sqlite.org/", icon: "/log/icons/sqlite.svg" },
  { label: "Firecrawl", href: "https://www.firecrawl.dev/", icon: "/log/icons/firecrawl.svg" },
  { label: "Tavily", href: "https://www.tavily.com/", icon: "/log/icons/tavily.svg" },
  { label: "LiquidType", href: "https://github.com/LuliYanng/LiquidType", icon: "/log/icons/liquidtype.png" },
];

function InlineLink({ label, href, icon }: { label: string; href: string; icon: string }) {
  return (
    <a className={styles.inlineLink} href={href} target="_blank" rel="noopener noreferrer">
      {icon ? (
        <img className={styles.linkIcon} src={icon} alt="" width="16" height="16" loading="lazy" />
      ) : (
        <span className={styles.linkMark} aria-hidden="true">{label.charAt(0).toUpperCase()}</span>
      )}
      <span>{label}</span>
      <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M5 11 11 5M5.5 5H11v5.5" /></svg>
    </a>
  );
}

export default function LogPage() {
  return (
    <>
      <SiteHeader />
      <main className={styles.page}>
        <header className={styles.hero}>
          <p className={styles.kicker}>DEVELOPMENT LOG · 2026</p>
          <h1>SayRel开发日志</h1>
          <p className={styles.intro}>从一条原生录音链路开始，逐步长成可以口述、翻译和提问的 macOS 语音输入工具。这里记录每次迭代做了什么，以及它建立在什么技术之上。</p>
          <div className={styles.metaLine}><span>开发记录</span><i /> <span>2026年11月3日 — 至今</span><i /> <span>{milestones.length} 次阶段更新</span></div>
        </header>

        <section className={styles.snapshot} aria-labelledby="snapshot-title">
          <div className={styles.snapshotCopy}>
            <p className={styles.sectionLabel}>项目概览</p>
            <h2 id="snapshot-title">把说出的想法，写进正在使用的应用。</h2>
            <p>SayRel 是一款仍在开发中的 macOS 语音输入应用。按下快捷键即可口述、翻译或提问；语音识别与文本处理服务可分别选择，历史与词典数据保存在本地。</p>
            <div className={styles.techLinks}>
              {references.map((item) => <InlineLink key={item.label} {...item} />)}
            </div>
          </div>
          <a className={styles.screenshot} href="/log/sayrel-home.png" target="_blank" rel="noreferrer" aria-label="在新标签页查看 SayRel 主窗口高清截图">
            <Image src="/log/sayrel-home.png" alt="SayRel macOS 主窗口，展示三种语音模式和本地使用统计" width={1080} height={750} priority />
          </a>
        </section>

        <section className={styles.features} aria-label="产品能力与实现">
          <article><span>01</span><h2>说话即输入</h2><p>全局快捷键启动口述，实时字幕、语音转写和文本润写共同完成从声音到文字的流程。</p></article>
          <article><span>02</span><h2>翻译与随心问</h2><p>切换语音模式即可翻译内容，或结合明确允许的选中文本和应用上下文提出问题。</p></article>
          <article><span>03</span><h2>可选服务，本地数据</h2><p>转写与润写供应商独立配置；历史保存在设备上，凭据使用 AES-256-GCM 加密。</p></article>
        </section>

        <section className={styles.gallery} aria-label="SayRel 应用界面">
          <a href="/log/sayrel-providers.png" target="_blank" rel="noreferrer"><Image src="/log/sayrel-providers.png" alt="SayRel 服务商配置界面高清截图" width={1080} height={750} loading="lazy" /></a>
          <a href="/log/sayrel-history.png" target="_blank" rel="noreferrer"><Image src="/log/sayrel-history.png" alt="SayRel 本地历史记录界面高清截图" width={1080} height={750} loading="lazy" /></a>
          <a href="/log/sayrel-settings.png" target="_blank" rel="noreferrer"><Image src="/log/sayrel-settings.png" alt="SayRel 应用设置界面高清截图" width={1080} height={750} loading="lazy" /></a>
        </section>

        <section className={styles.timeline} aria-labelledby="timeline-title">
          <div className={styles.timelineHead}><div><p className={styles.sectionLabel}>版本与进度</p><h2 id="timeline-title">开发时间线</h2></div><span>从新到旧</span></div>
          <div className={styles.entries}>
            {milestones.map((entry, index) => (
              <article className={styles.entry} key={entry.date} style={{ "--entry-index": index } as React.CSSProperties}>
                <div className={styles.entryRail}><span /></div>
                <div className={styles.entryBody}>
                  <div className={styles.entryMeta}><time dateTime={entry.date.replaceAll(".", "-")}>{entry.date}</time><span>{entry.version}</span></div>
                  <h3>{entry.title}</h3>
                  <p className={styles.entrySummary}>{entry.summary}</p>
                  <ul>{entry.details.map((detail) => <li key={detail}>{detail}</li>)}</ul>
                  <div className={styles.entryLinks}>{entry.links.map((link) => <InlineLink key={link.href} {...link} />)}</div>
                </div>
              </article>
            ))}
          </div>
        </section>
        <p className={styles.note}>开发记录依据项目提交历史与维护文档整理。提及第三方技术时，链接指向其官方网站或源码；具体服务是否参与处理取决于用户配置。</p>
      </main>
      <footer className={styles.footer}>© 2026 · SayRel</footer>
    </>
  );
}

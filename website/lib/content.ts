const zh = {
  nav: {
    devlog: "日志",
  },
  hero: {
    titleA: "随时随地",
    titleB: "大小说",
    sub: "按住快捷键，说话，松开。SayRel 把你说的话实时变成干净、可直接发送的文字，在 Mac 的任何输入框里。",
    primary: "下载 macOS",
  },
  speed: {
    qwertyLabel: "QWERTY键盘",
    qwertyValue: "45",
    sayrelLabel: "SayRel语音键盘",
    sayrelValue: "220",
    savingLabel: "节省时间",
    savingValue: "1天/周",
  },
  features: {
    eyebrow: "口述",
    title: "不止于转写",
    sub: "说出口的不用逐字成文。SayRel 听懂你的意思，替你整理成干净的书面文字。",
    items: [
      { title: "去除填充词", desc: "自动去除像“呃”、“嗯”和“你知道的”等填充词，使您的转录清晰专业。", image: "/homepage/Removes-filler.webp" },
      { title: "去除重复", desc: "自动检测并去除您讲话中不必要和重复的词汇，确保您的语言简洁易懂。", image: "/homepage/Removes-repetition.webp" },
      { title: "自动编辑", desc: "SayRel识别您在句子中自我更正的时刻，仅保留您最终的意图信息，避免杂乱和混淆。", image: "/homepage/Auto-edits.webp" },
      { title: "自动格式化", desc: "自动将口述的列表、步骤和要点整理成干净、结构化的文本，省去手动格式化的麻烦。", image: "/homepage/Auto-format.webp" },
      { title: "找到完美的词汇", desc: "SayRel让您轻松表达想法，确保您的信息易于理解，观点清晰传达。", image: "/homepage/Find-the-perfect-words.webp" },
      { title: "个性化风格和语气", desc: "SayRel 根据您的语气、措辞和写作习惯进行调整。个性化进度显示 SayRel 与您沟通方式的契合程度。", image: "/homepage/Personalization-progress.webp" },
      { title: "个人词典", desc: "SayRel识别对您重要的名称、术语和表达。无论是自动还是手动添加，您的词汇在每个应用和上下文中都保持准确。", image: "/homepage/Personal-dictionary.webp" },
      { title: "支持100多种语言", desc: "用任何语言说话或无缝混合，SayRel自动检测您的语言并转录您的讲话。", image: "/homepage/100+-languages-supported.webp" },
      { title: "每个应用的不同语调", desc: "SayRel根据您使用的应用调整语调和风格，从工作邮件到休闲聊天，确保一切符合上下文。", image: "/homepage/Different-tones-for-each-app.webp" },
    ],
  },
  translate: {
    eyebrow: "翻译",
    title: "边说边翻译",
    sub: "SayRel 立即将您的语音翻译成您选择的语言，使用当地人习惯的表达方式。",
    demoFrom: "这个功能什么时候上线？",
    demoTo: "When will this feature ship?",
  },
  ask: {
    eyebrow: "热词学习",
    title: "词典越用越懂你",
    sub: "开启后，SayRel 会把你本次口述和修改后的片段交给当前润写模型分析；通过校验的名称与术语自动进入词典，并支持撤销。",
    items: [
      { title: "从修改中学习", desc: "插入后继续编辑时，SayRel 会识别被你改写的名称、术语和惯用表达，而不是把整句重写都当作词条。" },
      { title: "复用当前润写模型", desc: "学习请求交给当前文本润写服务商处理；选择本地模型时，可让分析流程留在本机。" },
      { title: "自动入库，可撤销", desc: "通过校验的热词自动加入词典并发送通知；点按撤销会移除词条，并持久记住这次拒绝。" },
      { title: "后续口述更准确", desc: "已学习词条会随录音提交给语音识别与润写模型，让名字、项目代号和专业术语更稳定。" },
    ],
    screenshotAlt: "SayRel 设置窗口：开启自动学习热词",
  },
  privacy: {
    eyebrow: "服务商",
    title: "自定义配置",
    sub: "录音 → 转写 → 润写 → 插入。每一层都由你决定交给谁处理。",
    description:
      "SayRel 内置 33 个服务商预设：10 个语音转写、23 个文本润写，另支持 OpenAI Compatible、Ollama、LM Studio 与自定义转写协议。API Key 使用 AES-256-GCM 加密后保存在本机；Firecrawl 与 Tavily 可按需开启联网检索。",
    screenshotAlt: "SayRel 服务商页面：选择并配置语音转写或文本润写服务",
    pills: ["OpenAI", "DeepSeek", "Claude", "Gemini", "Qwen", "Kimi", "Ollama", "Whisper", "OpenAI Compatible", "自定义协议"],
    badges: ["语音转写", "文本润写", "联网检索"],
    highlights: [
      { title: "33", label: "内置服务商预设" },
      { title: "10", label: "语音转写服务" },
      { title: "23", label: "文本润写服务" },
      { title: "2", label: "联网检索服务" },
    ],
    items: [
      { title: "转写与润写分离", desc: "分别选择语音识别与文本润写服务，为速度、成本和成稿质量独立配置。" },
      { title: "凭据加密保存", desc: "API Key 使用 AES-256-GCM 加密后存入本地数据库，不写入普通设置 JSON。" },
      { title: "自定义服务接入", desc: "支持 OpenAI Compatible、Ollama、LM Studio、Whisper 与自定义转写协议。" },
      { title: "联网检索可选", desc: "Firecrawl 与 Tavily 独立配置，默认关闭，按需开启网页搜索与来源引用。" },
    ],
  },
  aiAssistant: {
    title: "不确定 SayRel 是否适合您？",
    ask: "询问",
    question: "告诉我为什么 SayRel 适合我？",
  },
};

export type Content = typeof zh;

export const content: Content = zh;

import type { Article, Brief, Project, Stats } from '~/types'

export const mockArticles: Article[] = Array.from({ length: 30 }, (_, i) => ({
  id: i + 1,
  title: [
    'OpenAI 发布 GPT-5，推理能力大幅提升',
    'Google DeepMind 推出新一代蛋白质预测模型 AlphaFold 3',
    'Anthropic 发布 Claude 4 系列模型，支持超长上下文',
    'Meta 开源 Llama 4，性能接近 GPT-4',
    'Stability AI 发布 Stable Diffusion 4，视频生成能力增强',
    'MIT 研究团队开发出新型神经网络架构，效率提升 10 倍',
    'Tesla 展示 Optimus 机器人最新进展：可完成复杂装配任务',
    '微软 Copilot 集成 GPT-5，Office 套件全面智能化',
    'Hugging Face 发布开源多模态模型 IDEFICS 2',
    'Apple 内部测试 AI 编程助手，或将集成至 Xcode',
    'NVIDIA 发布 Blackwell 架构 GPU，AI 训练性能翻倍',
    'AI 天气预报模型 GraphCast 准确率超越传统方法',
    'DeepMind 用 AI 发现 200 万种新晶体材料',
    'OpenAI 推出 Sora 视频生成 API，开发者可直接调用',
    'Google 将 Gemini 深度整合到 Android 系统中',
  ][i % 15],
  summary: [
    'OpenAI 最新一代大语言模型 GPT-5 正式发布，在多项基准测试中取得突破性进展，推理能力较 GPT-4 提升 40%...',
    'AlphaFold 3 能够预测蛋白质与 DNA、RNA 和药物分子的相互作用，将加速药物研发进程...',
    'Claude 4 系列支持 200K token 上下文窗口，在代码生成和深度分析任务上表现优异...',
    'Meta 开源 Llama 4 模型包含 8B 和 70B 两种规模，在多项评测中接近 GPT-4 水平...',
    '新版本在视频生成的一致性和时长上有显著提升，支持最高 1080p 分辨率...',
    '研究团队提出的新架构在 ImageNet 上达到 90.2% 的准确率，同时计算量减少 90%...',
    'Optimus 机器人已能在工厂环境中完成精细操作任务，包括零件装配和工具使用...',
    'Office 365 全线产品集成 AI 能力，包括 Word 文档生成、Excel 数据分析、PowerPoint 设计...',
    'Hugging Face 新模型支持图文混合理解，在多项视觉问答基准上刷新记录...',
    '据知情人士透露，Apple 正在内部测试 AI 编程助手，预计将在 WWDC 2025 上正式发布...',
    '基于全新 Blackwell 架构的 B200 GPU 在 AI 训练场景下性能达到 H100 的 2 倍...',
    'DeepMind 的 GraphCast 模型在中期天气预报中准确率超过 ECMWF 传统数值方法...',
    'AI 驱动的新材料发现系统已成功预测 200 万种稳定晶体结构，其中数十种具有工业应用潜力...',
    '开发者可通过 OpenAI API 直接调用 Sora 视频生成能力，按 token 计费...',
    'Android 15 将深度集成 Gemini AI 能力，包括智能回复、图像生成和实时翻译...',
  ][i % 15],
  source: ['newsapi', 'hackernews', 'arxiv'][i % 3],
  source_name: ['NewsAPI', 'Hacker News', 'ArXiv'][i % 3],
  url: `https://example.com/article/${i + 1}`,
  published_at: new Date(Date.now() - i * 3600000).toISOString(),
}))

export const mockProjects: Project[] = Array.from({ length: 20 }, (_, i) => {
  const languages = ['Python', 'TypeScript', 'Go', 'Rust', 'Python', 'Jupyter Notebook', 'C++', 'Swift']
  const lang = languages[i % languages.length]
  return {
    id: i + 1,
    name: [
      'langchain-ai/langchain',
      'pytorch/pytorch',
      'openai/openai-cookbook',
      'Significant-Gravitas/AutoGPT',
      'nomic-ai/gpt4all',
      'ggerganov/llama.cpp',
      'deepseek-ai/DeepSeek-Coder',
      'microsoft/autogen',
      'comfyanonymous/ComfyUI',
      'stanford-alpaca/stanford_alpaca',
      'ggerganov/whisper.cpp',
      'facebookresearch/segment-anything',
      'Stability-AI/stablediffusion',
      'THUDM/ChatGLM-6B',
      'suno-ai/bark',
      'Mozilla-Ocho/llamafile',
      'lllyasviel/Fooocus',
      'PKU-YuanGroup/Open-Sora-Plan',
      'vikhyat/moondream',
      'SYSTRAN/faster-whisper',
    ][i],
    description: [
      '构建基于语言模型的应用程序的框架',
      'PyTorch 开源机器学习框架',
      'OpenAI API 使用示例和最佳实践集合',
      'AI 自主代理实验平台',
      '在本地运行的 ChatGPT 替代品',
      '使用 C/C++ 实现 LLaMA 模型推理',
      'DeepSeek 系列代码大模型',
      '多代理对话框架，支持 LLM 代理协作',
      '基于节点的 Stable Diffusion 操作界面',
      '斯坦福 Alpaca 模型训练代码',
      '使用 C/C++ 实现 Whisper 语音识别',
      'Meta 的 SAM 图像分割模型',
      'Stability AI 的 Stable Diffusion 官方实现',
      '清华大学开源的中英双语对话模型',
      '基于 Transformer 的文本到音频生成模型',
      '将 LLM 转换为可执行文件的工具',
      'Stable Diffusion 的强大离线 UI',
      '开源视频生成模型计划',
      '超小型视觉语言模型',
      'Whisper 加速推理实现',
    ][i],
    url: `https://github.com/${['langchain-ai/langchain', 'pytorch/pytorch', 'openai/openai-cookbook', 'Significant-Gravitas/AutoGPT', 'nomic-ai/gpt4all', 'ggerganov/llama.cpp', 'deepseek-ai/DeepSeek-Coder', 'microsoft/autogen', 'comfyanonymous/ComfyUI', 'stanford-alpaca/stanford_alpaca', 'ggerganov/whisper.cpp', 'facebookresearch/segment-anything', 'Stability-AI/stablediffusion', 'THUDM/ChatGLM-6B', 'suno-ai/bark', 'Mozilla-Ocho/llamafile', 'lllyasviel/Fooocus', 'PKU-YuanGroup/Open-Sora-Plan', 'vikhyat/moondream', 'SYSTRAN/faster-whisper'][i]}`,
    language: lang,
    stars: Math.floor(Math.random() * 80000) + 5000,
    stars_today: Math.floor(Math.random() * 200) + 10,
    forks: Math.floor(Math.random() * 10000) + 500,
    topics: ['ai', 'machine-learning', 'deep-learning', lang.toLowerCase(), 'open-source'].slice(0, Math.floor(Math.random() * 3) + 2),
    collected_at: '2026-07-12',
  }
})

// Get unique languages from mock projects
export const mockLanguages: string[] = [...new Set(mockProjects.map(p => p.language))].sort()

export const mockStats: Stats = {
  today_news_count: 42,
  today_projects_count: 15,
  total_news_count: 500,
  last_collect_time: new Date().toISOString(),
  last_collect_status: 'completed',
  last_collect_run_id: 123,
  failed_sources: [],
  disabled_sources: [],
}

export const mockBriefs: Brief[] = [
  {
    id: 1,
    date: new Date().toISOString().split('T')[0],
    content: `# 今日精选

## 💼 行业动态

1. [OpenAI 发布 GPT-5，推理能力大幅提升](https://openai.com/blog/gpt-5): OpenAI 最新一代大语言模型 GPT-5 正式发布，在多项基准测试中取得突破性进展，推理能力较 GPT-4 提升 40%...

## 🗣 社区热议

1. [AI 自主代理实验平台 AutoGPT 引发热议](https://news.ycombinator.com/item?id=123): 开发者社区对 AI 自主代理的热度持续升温...

## 📄 论文速递

1. [MIT 研究团队开发出新型神经网络架构](https://arxiv.org/abs/1234.56789): 新架构在 ImageNet 上达到 90.2% 的准确率，同时计算量减少 90%...

## ⭐ 项目亮点

1. [langchain-ai/langchain](https://github.com/langchain-ai/langchain): 构建基于语言模型的应用程序的框架

---

今日概览：行业动态 1 条 | 社区热议 1 条 | 论文速递 1 条 | 项目亮点 1 条`,
    status: 'succeeded' as const,
    llm_provider: 'gpt-4o-mini',
    generated_at: new Date().toISOString(),
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  },
  {
    id: 2,
    date: '2026-07-24',
    content: `# 今日精选

## 💼 行业动态

1. [Google DeepMind 推出 AlphaFold 3](https://deepmind.google/alphafold3): 能够预测蛋白质与药物分子的相互作用...

---

今日概览：行业动态 1 条`,
    status: 'succeeded' as const,
    llm_provider: 'gpt-4o-mini',
    generated_at: '2026-07-24T09:35:00Z',
    created_at: '2026-07-24T09:35:00Z',
    updated_at: '2026-07-24T09:35:00Z',
  },
]

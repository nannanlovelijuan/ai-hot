-- AI 热点资讯源初始数据（50+ 源）
-- RSS 类型：直接订阅官方 RSS/Atom Feed
-- X 类型：通过 RSSHub 代理 Twitter/X 账号时间线

INSERT IGNORE INTO sources (id, name, handle, avatar, type, feed_url, site_url, lang, is_active) VALUES

-- ── 大模型与研究机构 ──────────────────────────────────────────────────────────
('src-anthropic',        'Anthropic',           'anthropic',       NULL, 'rss', 'https://www.anthropic.com/rss.xml',                           'https://www.anthropic.com',                      'en', 1),
('src-openai-blog',      'OpenAI Blog',         'openai',          NULL, 'rss', 'https://openai.com/blog/rss.xml',                             'https://openai.com/blog',                        'en', 1),
('src-google-ai-blog',   'Google AI Blog',      'googleai',        NULL, 'rss', 'https://blog.google/technology/ai/rss/',                      'https://blog.google/technology/ai',              'en', 1),
('src-deepmind',         'Google DeepMind',     'googledeepmi nd',  NULL, 'rss', 'https://deepmind.google/blog/rss.xml',                        'https://deepmind.google/blog',                   'en', 1),
('src-meta-ai',          'Meta AI',             'MetaAI',          NULL, 'rss', 'https://ai.meta.com/blog/feed/',                              'https://ai.meta.com/blog',                       'en', 1),
('src-microsoft-ai',     'Microsoft AI Blog',   'microsoft',       NULL, 'rss', 'https://blogs.microsoft.com/ai/feed/',                        'https://blogs.microsoft.com/ai',                 'en', 1),
('src-aws-ml',           'AWS Machine Learning','awscloud',        NULL, 'rss', 'https://aws.amazon.com/blogs/machine-learning/feed/',         'https://aws.amazon.com/blogs/machine-learning',  'en', 1),
('src-hf-blog',          'Hugging Face Blog',   'huggingface',     NULL, 'rss', 'https://huggingface.co/blog/feed.xml',                        'https://huggingface.co/blog',                    'en', 1),
('src-mistral',          'Mistral AI',          'MistralAI',       NULL, 'rss', 'https://mistral.ai/feed',                                     'https://mistral.ai',                             'en', 1),
('src-cohere',           'Cohere',              'cohere_ai',       NULL, 'rss', 'https://cohere.com/blog/rss',                                 'https://cohere.com/blog',                        'en', 1),

-- ── 学术 / 论文 ───────────────────────────────────────────────────────────────
('src-arxiv-cs-ai',      'arXiv cs.AI',         NULL,              NULL, 'rss', 'https://rss.arxiv.org/rss/cs.AI',                             'https://arxiv.org/list/cs.AI/recent',            'en', 1),
('src-arxiv-cs-lg',      'arXiv cs.LG',         NULL,              NULL, 'rss', 'https://rss.arxiv.org/rss/cs.LG',                             'https://arxiv.org/list/cs.LG/recent',            'en', 1),
('src-arxiv-cs-cl',      'arXiv cs.CL',         NULL,              NULL, 'rss', 'https://rss.arxiv.org/rss/cs.CL',                             'https://arxiv.org/list/cs.CL/recent',            'en', 1),
('src-paperswithcode',   'Papers With Code',    'paperswithcode',  NULL, 'rss', 'https://paperswithcode.com/latest.rss',                       'https://paperswithcode.com',                     'en', 1),
('src-distill',          'Distill.pub',         'distillpub',      NULL, 'rss', 'https://distill.pub/rss.xml',                                 'https://distill.pub',                            'en', 1),

-- ── 行业媒体（英文）────────────────────────────────────────────────────────────
('src-techcrunch-ai',    'TechCrunch AI',       'TechCrunch',      NULL, 'rss', 'https://techcrunch.com/category/artificial-intelligence/feed/','https://techcrunch.com/category/artificial-intelligence', 'en', 1),
('src-wired-ai',         'WIRED AI',            'WIRED',           NULL, 'rss', 'https://www.wired.com/feed/tag/artificial-intelligence/latest/rss', 'https://www.wired.com/tag/artificial-intelligence', 'en', 1),
('src-venturebeat-ai',   'VentureBeat AI',      'VentureBeat',     NULL, 'rss', 'https://venturebeat.com/category/ai/feed/',                   'https://venturebeat.com/category/ai',            'en', 1),
('src-the-decoder',      'The Decoder',         'TheDecoder_',     NULL, 'rss', 'https://the-decoder.com/feed/',                               'https://the-decoder.com',                        'en', 1),
('src-bensbites',        'Ben\'s Bites',         'bensbitesdaily',  NULL, 'rss', 'https://www.bensbites.com/feed',                              'https://www.bensbites.com',                      'en', 1),
('src-import-ai',        'Import AI',           'jackclarkSF',     NULL, 'rss', 'https://importai.substack.com/feed',                          'https://importai.substack.com',                  'en', 1),
('src-aiweekly',         'AI Weekly',           NULL,              NULL, 'rss', 'https://aiweekly.co/issues.rss',                              'https://aiweekly.co',                            'en', 1),
('src-synced',           'Synced Review',       'Synced_Global',   NULL, 'rss', 'https://syncedreview.com/feed/',                              'https://syncedreview.com',                       'en', 1),

-- ── 行业媒体（中文）────────────────────────────────────────────────────────────
('src-ithome',           'IT之家',              NULL,              NULL, 'rss', 'https://www.ithome.com/rss/',                                 'https://www.ithome.com',                         'zh', 1),
('src-36kr-ai',          '36氪 AI',             NULL,              NULL, 'rss', 'https://36kr.com/feed',                                       'https://36kr.com/information/technology',        'zh', 1),
('src-jiqizhixin',       '机器之心',            'mechanicalmind',  NULL, 'rss', 'https://jiqizhixin.com/rss',                                   'https://jiqizhixin.com',                         'zh', 1),
('src-xinzhiyuan',       '新智元',              NULL,              NULL, 'rss', 'https://www.smartaifuture.com/rss.xml',                       'https://new.qq.com/ch/ai',                       'zh', 1),
('src-leiphone',         '雷锋网 AI',            NULL,              NULL, 'rss', 'https://www.leiphone.com/feed',                               'https://www.leiphone.com/category/ai',           'zh', 1),
('src-aibase',           'AI之家',              NULL,              NULL, 'rss', 'https://www.aibase.com/rss.xml',                              'https://www.aibase.com',                         'zh', 1),
('src-qbitai',           '量子位',              'QbitAI',          NULL, 'rss', 'https://www.qbitai.com/rss',                                  'https://www.qbitai.com',                         'zh', 1),

-- ── 开发者 / 工具 ─────────────────────────────────────────────────────────────
('src-simonwillison',    'Simon Willison',      'simonw',          NULL, 'rss', 'https://simonwillison.net/atom/everything/',                  'https://simonwillison.net',                      'en', 1),
('src-andrej-karpathy',  'Andrej Karpathy',     'karpathy',        NULL, 'rss', 'https://karpathy.ai/rss.xml',                                 'https://karpathy.ai',                            'en', 1),
('src-lmsys',            'LMSYS Blog',          'lmsysorg',        NULL, 'rss', 'https://lmsys.org/feed.xml',                                  'https://lmsys.org',                              'en', 1),
('src-lilianweng',       'Lilian Weng',         'lilianweng',      NULL, 'rss', 'https://lilianweng.github.io/index.xml',                      'https://lilianweng.github.io',                   'en', 1),
('src-newsletter-ai',    'The AI Edge',         NULL,              NULL, 'rss', 'https://newsletter.theaiedge.io/feed',                        'https://newsletter.theaiedge.io',                'en', 1),
('src-langchain-blog',   'LangChain Blog',      'LangChainAI',     NULL, 'rss', 'https://blog.langchain.dev/rss/',                             'https://blog.langchain.dev',                     'en', 1),
('src-llamaindex',       'LlamaIndex Blog',     'llama_index',     NULL, 'rss', 'https://www.llamaindex.ai/blog/rss.xml',                      'https://www.llamaindex.ai/blog',                 'en', 1),

-- ── X (Twitter) 账号 — 通过 RSSHub 代理 ──────────────────────────────────────
-- RSSHub 需自行部署，将 https://rsshub.example.com 替换为实际地址。
('src-x-sama',           'Sam Altman',          'sama',            NULL, 'rss', 'https://rsshub.example.com/twitter/user/sama',                'https://x.com/sama',                             'en', 1),
('src-x-demishassabis',  'Demis Hassabis',      'demishassabis',   NULL, 'rss', 'https://rsshub.example.com/twitter/user/demishassabis',       'https://x.com/demishassabis',                    'en', 1),
('src-x-ylecun',         'Yann LeCun',          'ylecun',          NULL, 'rss', 'https://rsshub.example.com/twitter/user/ylecun',              'https://x.com/ylecun',                           'en', 1),
('src-x-karpathy',       'Andrej Karpathy',     'karpathy',        NULL, 'rss', 'https://rsshub.example.com/twitter/user/karpathy',            'https://x.com/karpathy',                         'en', 1),
('src-x-geoffreyhinton', 'Geoffrey Hinton',     'geoffreyhinton',  NULL, 'rss', 'https://rsshub.example.com/twitter/user/geoffreyhinton',      'https://x.com/geoffreyhinton',                   'en', 1),
('src-x-clementdelangue','Clément Delangue',    'ClementDelangue', NULL, 'rss', 'https://rsshub.example.com/twitter/user/ClementDelangue',     'https://x.com/ClementDelangue',                  'en', 1),
('src-x-emostaque',      'Emad Mostaque',       'EMostaque',       NULL, 'rss', 'https://rsshub.example.com/twitter/user/EMostaque',           'https://x.com/EMostaque',                        'en', 1),
('src-x-drjimfan',       'Dr. Jim Fan',         'DrJimFan',        NULL, 'rss', 'https://rsshub.example.com/twitter/user/DrJimFan',            'https://x.com/DrJimFan',                         'en', 1),
('src-x-openai',         'OpenAI (X)',           'OpenAI',          NULL, 'rss', 'https://rsshub.example.com/twitter/user/OpenAI',              'https://x.com/OpenAI',                           'en', 1),
('src-x-anthropicai',    'Anthropic (X)',        'AnthropicAI',     NULL, 'rss', 'https://rsshub.example.com/twitter/user/AnthropicAI',         'https://x.com/AnthropicAI',                      'en', 1),
('src-x-googleai',       'Google AI (X)',        'GoogleAI',        NULL, 'rss', 'https://rsshub.example.com/twitter/user/GoogleAI',            'https://x.com/GoogleAI',                         'en', 1),
('src-x-huggingface',    'Hugging Face (X)',     'huggingface',     NULL, 'rss', 'https://rsshub.example.com/twitter/user/huggingface',         'https://x.com/huggingface',                      'en', 1),
('src-x-aidan-gomez',    'Aidan Gomez',         'aidangomez',      NULL, 'rss', 'https://rsshub.example.com/twitter/user/aidangomez',          'https://x.com/aidangomez',                       'en', 1),
('src-x-pirroh',         'Emanuele Fronza',     'pirroh',          NULL, 'rss', 'https://rsshub.example.com/twitter/user/pirroh',              'https://x.com/pirroh',                           'en', 1),
('src-x-simonw',         'Simon Willison (X)',   'simonw',          NULL, 'rss', 'https://rsshub.example.com/twitter/user/simonw',              'https://x.com/simonw',                           'en', 1),
('src-x-bindureddy',     'Bindu Reddy',         'bindureddy',      NULL, 'rss', 'https://rsshub.example.com/twitter/user/bindureddy',          'https://x.com/bindureddy',                       'en', 1),
('src-x-hardmaru',       'hardmaru',            'hardmaru',        NULL, 'rss', 'https://rsshub.example.com/twitter/user/hardmaru',            'https://x.com/hardmaru',                         'en', 1),
('src-x-zhanghaohan6258','张浩翰',              'zhanghaohan6258', NULL, 'rss', 'https://rsshub.example.com/twitter/user/zhanghaohan6258',      'https://x.com/zhanghaohan6258',                  'zh', 1),
('src-x-tuturetom',      'tuturetom',           'tuturetom',       NULL, 'rss', 'https://rsshub.example.com/twitter/user/tuturetom',           'https://x.com/tuturetom',                        'zh', 1);

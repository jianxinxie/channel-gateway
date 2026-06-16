import React, { useEffect, useMemo, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  Bell,
  Bot,
  CalendarDays,
  CheckCircle2,
  ChevronDown,
  CircleDot,
  Download,
  Edit3,
  Filter,
  Gauge,
  Inbox,
  LayoutDashboard,
  Link2,
  MessageCircle,
  MoreHorizontal,
  Plus,
  RefreshCw,
  Search,
  Send,
  Settings,
  ShieldAlert,
  Sparkles,
  UserRoundCheck,
  Users,
  Workflow,
  Zap
} from "lucide-react";
import "./styles.css";

const API_BASE = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080/api/v1";
const DEFAULT_TENANT_ID = "00000000-0000-0000-0000-000000000001";

type Account = {
  id: string;
  tenant_id: string;
  provider: string;
  account_name: string;
  external_account_id: string;
  status: string;
  scopes: string;
  last_sync_at?: string;
  token_expires_at?: string;
};

type Comment = {
  id: string;
  account_id: string;
  provider: string;
  external_user_id: string;
  user_nickname: string;
  content: string;
  intent: string;
  status: string;
  commented_at?: string;
};

type ReplyTask = {
  id: string;
  comment_id: string;
  account_id: string;
  provider: string;
  reply_text: string;
  status: string;
  risk_level: string;
  generated_by: string;
};

type Lead = {
  id: string;
  account_id: string;
  provider: string;
  external_user_id: string;
  nickname: string;
  intent: string;
  lead_score: number;
  guide_keyword: string;
  private_message_status: string;
  status: string;
};

type DMSession = {
  id: string;
  account_id: string;
  provider: string;
  external_user_id: string;
  user_nickname: string;
  status: string;
  bot_enabled: boolean;
  bot_turn_count: number;
  last_message_at?: string;
};

type DirectMessage = {
  id: string;
  session_id: string;
  direction: string;
  sender_type: string;
  content: string;
  created_at: string;
};

type DMReplyTask = {
  id: string;
  session_id: string;
  reply_text: string;
  status: string;
  risk_level: string;
  generated_by: string;
};

type ReplyRule = {
  id: string;
  tenant_id: string;
  name: string;
  provider: string;
  keywords: string;
  intent: string;
  reply_template: string;
  priority: number;
  enabled: boolean;
  created_at: string;
  updated_at: string;
};

type RuleInput = {
  name: string;
  provider: string;
  keywords: string;
  intent: string;
  reply_template: string;
  priority: number;
  enabled: boolean;
};

type GatewayData = {
  accounts: Account[];
  comments: Comment[];
  replyTasks: ReplyTask[];
  leads: Lead[];
  sessions: DMSession[];
  dmTasks: DMReplyTask[];
  rules: ReplyRule[];
};

type PageKey = "dashboard" | "comments" | "inbox" | "leads" | "rules" | "accounts";

async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers ?? {})
    }
  });
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) {
    const message = payload?.error?.message ?? response.statusText;
    throw new Error(message);
  }
  if (!Object.prototype.hasOwnProperty.call(payload, "data")) {
    throw new Error("invalid api response");
  }
  return payload.data as T;
}

function App() {
  const [page, setPage] = useState<PageKey>("dashboard");
  const [data, setData] = useState<GatewayData>({
    accounts: [],
    comments: [],
    replyTasks: [],
    leads: [],
    sessions: [],
    dmTasks: [],
    rules: []
  });
  const [loading, setLoading] = useState(false);
  const [notice, setNotice] = useState("准备就绪");
  const [selectedSessionID, setSelectedSessionID] = useState<string>("");
  const [messages, setMessages] = useState<DirectMessage[]>([]);

  const selectedAccount = data.accounts[0];
  const selectedSession = useMemo(
    () => data.sessions.find((item) => item.id === selectedSessionID) ?? data.sessions[0],
    [data.sessions, selectedSessionID]
  );

  async function refresh() {
    setLoading(true);
    try {
      const [accounts, comments, replyTasks, leads, sessions, dmTasks, rules] = await Promise.all([
        api<Account[]>("/accounts"),
        api<Comment[]>("/comments"),
        api<ReplyTask[]>("/reply-tasks"),
        api<Lead[]>("/leads"),
        api<DMSession[]>("/direct-message-sessions"),
        api<DMReplyTask[]>("/direct-message-reply-tasks"),
        api<ReplyRule[]>("/reply-rules")
      ]);
      setData({ accounts, comments, replyTasks, leads, sessions, dmTasks, rules });
      if (!selectedSessionID && sessions.length > 0) {
        setSelectedSessionID(sessions[0].id);
      }
      setNotice("数据已刷新");
    } catch (error) {
      setNotice(error instanceof Error ? error.message : "刷新失败");
    } finally {
      setLoading(false);
    }
  }

  async function loadMessages(sessionID?: string) {
    const id = sessionID ?? selectedSession?.id;
    if (!id) {
      setMessages([]);
      return;
    }
    try {
      const items = await api<DirectMessage[]>(`/direct-message-sessions/${id}/messages`);
      setMessages(items);
    } catch (error) {
      setNotice(error instanceof Error ? error.message : "读取私信失败");
    }
  }

  useEffect(() => {
    void refresh();
  }, []);

  useEffect(() => {
    void loadMessages(selectedSession?.id);
  }, [selectedSession?.id]);

  const actions = {
    refresh,
    createAccount: async () => {
      try {
        await api<Account>("/mock/accounts", {
          method: "POST",
          body: JSON.stringify({
            tenant_id: DEFAULT_TENANT_ID,
            provider: "douyin",
            account_name: `测试抖音号 ${data.accounts.length + 1}`
          })
        });
        setNotice("Mock 账号已创建");
        await refresh();
      } catch (error) {
        setNotice(error instanceof Error ? error.message : "创建账号失败");
      }
    },
    syncPosts: async (accountID?: string) => {
      if (!accountID) return setNotice("请先创建渠道账号");
      await api(`/accounts/${accountID}/sync-posts`, { method: "POST" });
      setNotice("作品同步完成");
      await refresh();
    },
    syncComments: async (accountID?: string) => {
      if (!accountID) return setNotice("请先创建渠道账号");
      await api(`/accounts/${accountID}/sync-comments`, { method: "POST" });
      setNotice("评论同步完成");
      await refresh();
    },
    approveReply: async (id: string) => {
      await api(`/reply-tasks/${id}/approve`, { method: "POST" });
      setNotice("已批准公开回复");
      await refresh();
    },
    skipReply: async (id: string) => {
      await api(`/reply-tasks/${id}/skip`, { method: "POST" });
      setNotice("已跳过回复任务");
      await refresh();
    },
    mockDM: async (content: string) => {
      if (!selectedAccount) return setNotice("请先创建渠道账号");
      await api("/mock/direct-messages", {
        method: "POST",
        body: JSON.stringify({
          account_id: selectedAccount.id,
          external_user_id: "mock_user_price",
          user_nickname: "小丸子",
          content
        })
      });
      setNotice("Mock 私信已进入队列");
      await refresh();
    },
    handoff: async (sessionID: string) => {
      await api(`/direct-message-sessions/${sessionID}/handoff`, { method: "POST" });
      setNotice("已转人工");
      await refresh();
    },
    enableBot: async (sessionID: string) => {
      await api(`/direct-message-sessions/${sessionID}/enable-bot`, { method: "POST" });
      setNotice("Bot 已恢复");
      await refresh();
    },
    saveRule: async (id: string | undefined, input: RuleInput) => {
      const payload = {
        tenant_id: DEFAULT_TENANT_ID,
        name: input.name,
        provider: input.provider,
        keywords: input.keywords,
        intent: input.intent,
        reply_template: input.reply_template,
        priority: input.priority,
        enabled: input.enabled
      };
      if (id) {
        await api(`/reply-rules/${id}`, {
          method: "PUT",
          body: JSON.stringify(payload)
        });
        setNotice("规则已保存");
      } else {
        await api("/reply-rules", {
          method: "POST",
          body: JSON.stringify(payload)
        });
        setNotice("规则已创建");
      }
      await refresh();
    },
    toggleRule: async (rule: ReplyRule) => {
      await api(`/reply-rules/${rule.id}/${rule.enabled ? "disable" : "enable"}`, { method: "POST" });
      setNotice(rule.enabled ? "规则已停用" : "规则已启用");
      await refresh();
    }
  };

  return (
    <div className="shell">
      <Sidebar page={page} onPage={setPage} />
      <main className="workspace">
        <Topbar title={titleFor(page)} loading={loading} notice={notice} onRefresh={refresh} />
        {page === "dashboard" && <DashboardPage data={data} />}
        {page === "comments" && <CommentsPage data={data} actions={actions} />}
        {page === "inbox" && (
          <InboxPage
            data={data}
            selectedSession={selectedSession}
            messages={messages}
            onSelectSession={setSelectedSessionID}
            actions={actions}
          />
        )}
        {page === "leads" && <LeadsPage data={data} />}
        {page === "rules" && <RulesPage data={data} actions={actions} />}
        {page === "accounts" && <AccountsPage data={data} account={selectedAccount} actions={actions} />}
      </main>
    </div>
  );
}

function Sidebar({ page, onPage }: { page: PageKey; onPage: (page: PageKey) => void }) {
  const items = [
    { key: "dashboard" as const, label: "概览", icon: LayoutDashboard },
    { key: "comments" as const, label: "评论工作台", icon: MessageCircle },
    { key: "inbox" as const, label: "私信 Inbox", icon: Inbox, badge: "12" },
    { key: "leads" as const, label: "线索管理", icon: Users },
    { key: "rules" as const, label: "自动化规则", icon: Workflow },
    { key: "accounts" as const, label: "渠道账号", icon: Link2 },
  ];
  return (
    <aside className="sidebar">
      <div className="brand">
        <div className="brandMark"><Sparkles size={20} /></div>
        <div>
          <strong>AgentFlow</strong>
          <span>社交评论网关</span>
        </div>
      </div>
      <nav className="nav">
        {items.map((item) => {
          const Icon = item.icon;
          return (
            <button key={item.key} className={page === item.key ? "active" : ""} onClick={() => onPage(item.key)}>
              <Icon size={18} />
              <span>{item.label}</span>
              {item.badge && <em>{item.badge}</em>}
            </button>
          );
        })}
      </nav>
      <div className="quickStart">
        <strong>快速上手</strong>
        <p>完成以下步骤，快速接入评论网关</p>
        <div className="progress"><span style={{ width: "50%" }} /></div>
        {["创建智能体", "绑定渠道账号", "同步作品评论", "查看线索报表"].map((item, index) => (
          <div className="step" key={item}>
            <CircleDot size={15} className={index < 2 ? "done" : ""} />
            <span>{item}</span>
          </div>
        ))}
      </div>
      <div className="profile">
        <Avatar name="张小明" />
        <div>
          <strong>张小明</strong>
          <span>超级管理员</span>
        </div>
        <ChevronDown size={16} />
      </div>
    </aside>
  );
}

function Topbar({ title, loading, notice, onRefresh }: { title: string; loading: boolean; notice: string; onRefresh: () => void }) {
  return (
    <header className="topbar">
      <div>
        <h1>{title}</h1>
        <span>{notice}</span>
      </div>
      <div className="topActions">
        <label className="search">
          <Search size={18} />
          <input placeholder="搜索评论、用户、规则或账号..." />
        </label>
        <button className="iconButton" onClick={onRefresh} title="刷新">
          <RefreshCw size={18} className={loading ? "spin" : ""} />
        </button>
        <button className="iconButton" title="通知"><Bell size={18} /></button>
        <button className="ghostButton">帮助中心</button>
      </div>
    </header>
  );
}

function DashboardPage({ data }: { data: GatewayData }) {
  const highValue = data.comments.filter((item) => item.intent && item.intent !== "unknown" && item.intent !== "risk").length;
  return (
    <section className="pageStack">
      <StatsGrid>
        <StatCard label="渠道账号" value={data.accounts.length} delta="+20%" icon={Link2} tone="blue" />
        <StatCard label="今日评论" value={data.comments.length} delta="+18%" icon={MessageCircle} tone="green" />
        <StatCard label="高意向评论" value={highValue} delta="+24%" icon={Gauge} tone="purple" />
        <StatCard label="待处理任务" value={data.replyTasks.filter((task) => task.status !== "sent").length} delta="+11%" icon={CheckCircle2} tone="orange" />
      </StatsGrid>
      <div className="dashboardGrid">
        <Panel title="评论与线索趋势" action="近 7 天">
          <LineChart />
        </Panel>
        <Panel title="智能体使用 Top 5">
          <Ranking />
        </Panel>
      </div>
      <div className="threeGrid">
        <Panel title="最近使用">
          <RecentList items={data.accounts.map((item) => item.account_name || item.provider).slice(0, 4)} />
        </Panel>
        <Panel title="系统资源使用">
          <ResourceBars />
        </Panel>
        <Panel title="系统公告">
          <AnnouncementList />
        </Panel>
      </div>
    </section>
  );
}

function CommentsPage({ data, actions }: { data: GatewayData; actions: ActionBag }) {
  const selectedTask = data.replyTasks.find((task) => task.status === "pending" || task.status === "manual_required") ?? data.replyTasks[0];
  const selectedComment = selectedTask ? data.comments.find((item) => item.id === selectedTask.comment_id) : data.comments[0];
  return (
    <section className="pageStack">
      <StatsGrid>
        <StatCard label="待处理评论" value={data.comments.filter((item) => item.status !== "replied").length} delta="-18%" icon={MessageCircle} tone="purple" />
        <StatCard label="高意向评论" value={data.comments.filter((item) => item.intent !== "unknown" && item.intent !== "risk").length} delta="+24%" icon={Gauge} tone="green" />
        <StatCard label="高风险评论" value={data.comments.filter((item) => item.intent === "risk").length} delta="+12%" icon={ShieldAlert} tone="orange" />
        <StatCard label="今日已回复" value={data.replyTasks.filter((item) => item.status === "sent").length} delta="+31%" icon={CheckCircle2} tone="blue" />
      </StatsGrid>
      <div className="commentLayout">
        <Panel title="来源内容">
          <SourceList comments={data.comments} />
        </Panel>
        <Panel title="评论列表" className="widePanel">
          <Toolbar />
          <CommentRows comments={data.comments} tasks={data.replyTasks} />
        </Panel>
        <Panel title="AI 回复助手">
          <ReplyAssistant comment={selectedComment} task={selectedTask} actions={actions} />
        </Panel>
      </div>
    </section>
  );
}

function InboxPage({
  data,
  selectedSession,
  messages,
  onSelectSession,
  actions
}: {
  data: GatewayData;
  selectedSession?: DMSession;
  messages: DirectMessage[];
  onSelectSession: (id: string) => void;
  actions: ActionBag;
}) {
  return (
    <section className="pageStack">
      <StatsGrid>
        <StatCard label="进行中会话" value={data.sessions.filter((item) => item.status === "open").length} delta="+18%" icon={MessageCircle} tone="purple" />
        <StatCard label="Bot 自动接待" value={data.sessions.filter((item) => item.bot_enabled).length} delta="+24%" icon={Bot} tone="green" />
        <StatCard label="等待人工接管" value={data.sessions.filter((item) => item.status === "handoff").length} delta="-8%" icon={UserRoundCheck} tone="orange" />
        <StatCard label="今日私信数" value={data.dmTasks.length} delta="+15%" icon={Send} tone="blue" />
      </StatsGrid>
      <div className="inboxLayout">
        <Panel title="会话列表">
          <div className="tabs">
            <button className="selected">全部 {data.sessions.length}</button>
            <button>进行中</button>
            <button>待接管</button>
          </div>
          <div className="sessionList">
            {data.sessions.map((session) => (
              <button
                key={session.id}
                className={selectedSession?.id === session.id ? "session selected" : "session"}
                onClick={() => onSelectSession(session.id)}
              >
                <Avatar name={session.user_nickname || session.external_user_id} />
                <span>
                  <strong>{session.user_nickname || session.external_user_id}</strong>
                  <small>{session.bot_enabled ? "Bot 自动接待" : "人工接管中"}</small>
                </span>
                <StatusPill value={session.status} />
              </button>
            ))}
          </div>
        </Panel>
        <Panel title={selectedSession?.user_nickname || "私信会话"} className="chatPanel" action={selectedSession?.bot_enabled ? "转人工" : "Bot 已禁用"}>
          <div className="messageArea">
            {messages.map((message) => (
              <div key={message.id} className={message.direction === "outbound" ? "bubbleRow outbound" : "bubbleRow"}>
                <div className="bubble">
                  <small>{message.sender_type}</small>
                  <p>{message.content}</p>
                </div>
              </div>
            ))}
            {messages.length === 0 && <EmptyState text="暂无私信消息" />}
          </div>
          <div className="composer">
            <button onClick={() => actions.mockDM("价格")}>Mock 价格咨询</button>
            <button onClick={() => actions.mockDM("人工")}>Mock 人工接管</button>
            <button className="primary" onClick={() => actions.mockDM("资料")}>发送 Mock 私信</button>
          </div>
        </Panel>
        <Panel title="线索详情">
          {selectedSession ? (
            <div className="detailList">
              <Avatar name={selectedSession.user_nickname || selectedSession.external_user_id} large />
              <h3>{selectedSession.user_nickname || selectedSession.external_user_id}</h3>
              <Detail label="会话状态" value={selectedSession.status} />
              <Detail label="Bot 轮次" value={String(selectedSession.bot_turn_count)} />
              <Detail label="接待方式" value={selectedSession.bot_enabled ? "Bot 自动接待" : "人工接管"} />
              <button className="fullButton" onClick={() => actions.handoff(selectedSession.id)}>转人工接管</button>
              <button className="fullButton" onClick={() => actions.enableBot(selectedSession.id)}>恢复 Bot 会话</button>
            </div>
          ) : (
            <EmptyState text="暂无会话" />
          )}
        </Panel>
      </div>
    </section>
  );
}

function LeadsPage({ data }: { data: GatewayData }) {
  return (
    <section className="pageStack">
      <StatsGrid>
        <StatCard label="总线索数" value={data.leads.length} delta="+18.6%" icon={Users} tone="blue" />
        <StatCard label="高意向线索" value={data.leads.filter((item) => item.lead_score >= 70).length} delta="+22.4%" icon={Sparkles} tone="purple" />
        <StatCard label="已私信" value={data.leads.filter((item) => item.private_message_status === "received").length} delta="+15.3%" icon={MessageCircle} tone="green" />
        <StatCard label="已转化" value={data.leads.filter((item) => item.status === "converted").length} delta="+11.2%" icon={CheckCircle2} tone="orange" />
      </StatsGrid>
      <div className="leadGrid">
        <Panel title="线索转化漏斗">
          <Funnel leads={data.leads} />
        </Panel>
        <Panel title="线索趋势">
          <LineChart compact />
        </Panel>
      </div>
      <Panel title="线索列表">
        <LeadTable leads={data.leads} />
      </Panel>
    </section>
  );
}

function RulesPage({ data, actions }: { data: GatewayData; actions: ActionBag }) {
  const [selectedRuleID, setSelectedRuleID] = useState<string>("");
  const isCreating = selectedRuleID === "__new__";
  const selectedRule = isCreating ? undefined : data.rules.find((rule) => rule.id === selectedRuleID) ?? data.rules[0];
  const [form, setForm] = useState<RuleInput>(() => ruleToForm(selectedRule));

  useEffect(() => {
    setForm(ruleToForm(selectedRule));
  }, [selectedRule?.id]);

  const enabledCount = data.rules.filter((rule) => rule.enabled).length;
  const disabledCount = data.rules.length - enabledCount;
  const riskRuleCount = data.rules.filter((rule) => rule.intent === "risk" || rule.name.includes("敏感")).length;

  function updateForm(field: keyof RuleInput, value: string | number | boolean) {
    setForm((current) => ({ ...current, [field]: value }));
  }

  function startCreate() {
    setSelectedRuleID("__new__");
    setForm(ruleToForm(undefined));
  }
  return (
    <section className="rulesLayout">
      <div className="rulesMain">
        <StatsGrid>
          <StatCard label="启用规则" value={enabledCount} delta="当前生效" icon={Zap} tone="purple" />
          <StatCard label="停用规则" value={disabledCount} delta="待调整" icon={Send} tone="green" />
          <StatCard label="风险规则" value={riskRuleCount} delta="人工优先" icon={ShieldAlert} tone="orange" />
          <StatCard label="规则总数" value={data.rules.length} delta="reply_rules" icon={MessageCircle} tone="blue" />
        </StatsGrid>
        <Panel title="规则列表">
          <div className="tableToolbar">
            <label className="search inline"><Search size={16} /><input placeholder="搜索规则名称或关键词" /></label>
            <button className="ghostButton"><Filter size={16} />筛选</button>
            <button className="primaryButton" onClick={startCreate}><Plus size={16} />新建规则</button>
          </div>
          <table className="dataTable">
            <thead><tr><th>规则名称</th><th>关键词</th><th>状态</th><th>意图</th><th>优先级</th><th>操作</th></tr></thead>
            <tbody>
              {data.rules.map((rule) => (
                <tr key={rule.id}>
                  <td><strong>{rule.name}</strong><small>{rule.provider || "全部平台"}</small></td>
                  <td>{rule.keywords || "-"}</td>
                  <td><StatusPill value={rule.enabled ? "enabled" : "disabled"} /></td>
                  <td><StatusPill value={rule.intent || "general"} /></td>
                  <td>{rule.priority}</td>
                  <td>
                    <div className="rowActions">
                      <button className="linkButton" onClick={() => setSelectedRuleID(rule.id)}><Edit3 size={16} />编辑</button>
                      <button className="linkButton" onClick={() => actions.toggleRule(rule)}>{rule.enabled ? "停用" : "启用"}</button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {data.rules.length === 0 && <EmptyState text="暂无自动化规则" />}
        </Panel>
      </div>
      <Panel title={selectedRule ? "编辑规则" : "新建规则"} className="ruleDrawer">
        <label className="field"><span>规则名称</span><input value={form.name} onChange={(event) => updateForm("name", event.target.value)} /></label>
        <label className="field"><span>平台</span>
          <select value={form.provider} onChange={(event) => updateForm("provider", event.target.value)}>
            <option value="">全部平台</option>
            <option value="douyin">抖音</option>
            <option value="xiaohongshu">小红书</option>
          </select>
        </label>
        <label className="field"><span>意图</span>
          <select value={form.intent} onChange={(event) => updateForm("intent", event.target.value)}>
            <option value="price">价格咨询</option>
            <option value="signup">报名预约</option>
            <option value="resource">资料领取</option>
            <option value="purchase">购买咨询</option>
            <option value="general">默认高意向</option>
            <option value="risk">高风险</option>
          </select>
        </label>
        <label className="field"><span>关键词</span><input value={form.keywords} onChange={(event) => updateForm("keywords", event.target.value)} /></label>
        <label className="field"><span>回复模板</span><textarea value={form.reply_template} onChange={(event) => updateForm("reply_template", event.target.value)} /></label>
        <label className="field"><span>优先级</span><input type="number" min={1} value={form.priority} onChange={(event) => updateForm("priority", Number(event.target.value))} /></label>
        <label className="checkField"><input type="checkbox" checked={form.enabled} onChange={(event) => updateForm("enabled", event.target.checked)} /><span>启用规则</span></label>
        <button className="primaryButton full" disabled={!form.name || !form.reply_template} onClick={() => actions.saveRule(selectedRule?.id, form)}>保存规则</button>
      </Panel>
    </section>
  );
}

function AccountsPage({ data, account, actions }: { data: GatewayData; account?: Account; actions: ActionBag }) {
  return (
    <section className="pageStack">
      <StatsGrid>
        <StatCard label="已连接账号" value={data.accounts.length} delta="+20%" icon={Users} tone="blue" />
        <StatCard label="抖音账号" value={data.accounts.filter((item) => item.provider === "douyin").length} delta="+14%" icon={MessageCircle} tone="dark" />
        <StatCard label="小红书账号" value={data.accounts.filter((item) => item.provider === "xiaohongshu").length} delta="+33%" icon={Inbox} tone="red" />
        <StatCard label="授权即将过期" value={0} delta="30 天内" icon={ShieldAlert} tone="orange" />
      </StatsGrid>
      <div className="accountsLayout">
        <Panel title="抖音账号" className="accountCard">
          {account ? (
            <>
              <StatusPill value="已授权" />
              <h2>{account.account_name}</h2>
              <Detail label="账号 ID" value={account.external_account_id} />
              <Detail label="授权范围" value={account.scopes || "mock"} />
              <Detail label="最近同步" value={formatTime(account.last_sync_at)} />
              <div className="buttonRow">
                <button className="primaryButton" onClick={() => actions.syncPosts(account.id)}>同步作品</button>
                <button className="ghostButton" onClick={() => actions.syncComments(account.id)}>同步评论</button>
              </div>
            </>
          ) : (
            <EmptyState text="暂无渠道账号" />
          )}
        </Panel>
        <Panel title="小红书账号">
          <div className="mockBox">
            <Sparkles size={72} />
            <h2>Mock / 待接入</h2>
            <p>小红书平台接入中，敬请期待</p>
          </div>
        </Panel>
        <Panel title="渠道账号接入流程">
          {["绑定账号", "授权成功", "同步作品", "同步评论"].map((item, index) => (
            <div className="timeline" key={item}>
              <span>{index + 1}</span>
              <div><strong>{item}</strong><p>{flowText(index)}</p></div>
            </div>
          ))}
          <button className="primaryButton full" onClick={actions.createAccount}>绑定 Mock 账号</button>
        </Panel>
      </div>
      <Panel title="渠道账号管理">
        <div className="tableToolbar">
          <button className="primaryButton" onClick={actions.createAccount}><Plus size={16} />绑定账号</button>
          <button className="ghostButton" onClick={() => actions.refresh()}><RefreshCw size={16} />刷新</button>
        </div>
        <table className="dataTable">
          <thead><tr><th>平台</th><th>账号名称</th><th>授权状态</th><th>最近同步</th><th>操作</th></tr></thead>
          <tbody>
            {data.accounts.map((item) => (
              <tr key={item.id}>
                <td><ProviderBadge provider={item.provider} /></td>
                <td><strong>{item.account_name}</strong><small>{item.external_account_id}</small></td>
                <td><StatusPill value={item.status} /></td>
                <td>{formatTime(item.last_sync_at)}</td>
                <td><button className="linkButton" onClick={() => actions.syncComments(item.id)}>同步评论</button></td>
              </tr>
            ))}
          </tbody>
        </table>
      </Panel>
    </section>
  );
}

type ActionBag = {
  refresh: () => Promise<void>;
  createAccount: () => Promise<void>;
  syncPosts: (accountID?: string) => Promise<void> | void;
  syncComments: (accountID?: string) => Promise<void> | void;
  approveReply: (id: string) => Promise<void>;
  skipReply: (id: string) => Promise<void>;
  mockDM: (content: string) => Promise<void> | void;
  handoff: (sessionID: string) => Promise<void>;
  enableBot: (sessionID: string) => Promise<void>;
  saveRule: (id: string | undefined, input: RuleInput) => Promise<void>;
  toggleRule: (rule: ReplyRule) => Promise<void>;
};

function StatsGrid({ children }: { children: React.ReactNode }) {
  return <div className="statsGrid">{children}</div>;
}

function StatCard({ label, value, delta, icon: Icon, tone }: { label: string; value: number; delta: string; icon: React.ElementType; tone: string }) {
  return (
    <div className="statCard">
      <div>
        <span>{label}</span>
        <strong>{value.toLocaleString()}</strong>
        <small>{delta}</small>
      </div>
      <div className={`statIcon ${tone}`}><Icon size={28} /></div>
    </div>
  );
}

function Panel({ title, action, className = "", children }: { title: string; action?: string; className?: string; children: React.ReactNode }) {
  return (
    <section className={`panel ${className}`}>
      <div className="panelHeader">
        <h2>{title}</h2>
        {action && <button className="linkButton">{action}</button>}
      </div>
      {children}
    </section>
  );
}

function Toolbar() {
  return (
    <div className="tableToolbar">
      <button className="tabActive">全部</button>
      <button>待审批</button>
      <button>已回复</button>
      <button>高风险</button>
      <button className="ghostButton"><CalendarDays size={16} />今天</button>
      <button className="ghostButton"><Filter size={16} />筛选</button>
    </div>
  );
}

function SourceList({ comments }: { comments: Comment[] }) {
  const list = comments.slice(0, 5);
  return (
    <div className="sourceList">
      {list.map((comment) => (
        <div className="sourceItem" key={comment.id}>
          <div className="thumb"><MessageCircle size={18} /></div>
          <div><strong>{comment.content}</strong><small>{comment.provider}</small></div>
          <b>{comment.intent}</b>
        </div>
      ))}
      {list.length === 0 && <EmptyState text="暂无评论来源" />}
    </div>
  );
}

function CommentRows({ comments, tasks }: { comments: Comment[]; tasks: ReplyTask[] }) {
  return (
    <div className="commentRows">
      {comments.map((comment) => {
        const task = tasks.find((item) => item.comment_id === comment.id);
        return (
          <div className="commentRow" key={comment.id}>
            <input type="checkbox" />
            <Avatar name={comment.user_nickname || comment.external_user_id} />
            <div className="commentMain">
              <strong>{comment.user_nickname || comment.external_user_id}<small>{formatTime(comment.commented_at)}</small></strong>
              <p>{comment.content}</p>
              <div><StatusPill value={comment.intent} /><StatusPill value={comment.status} /></div>
            </div>
            <StatusPill value={task?.status ?? "未生成"} />
            <MoreHorizontal size={18} />
          </div>
        );
      })}
      {comments.length === 0 && <EmptyState text="暂无评论" />}
    </div>
  );
}

function ReplyAssistant({ comment, task, actions }: { comment?: Comment; task?: ReplyTask; actions: ActionBag }) {
  return (
    <div className="replyAssistant">
      {comment ? (
        <>
          <div className="selectedComment">
            <Avatar name={comment.user_nickname || comment.external_user_id} />
            <div><strong>{comment.user_nickname || comment.external_user_id}</strong><p>{comment.content}</p></div>
          </div>
          <Detail label="意图识别" value={comment.intent} />
          <Detail label="风险等级" value={task?.risk_level ?? "low"} />
          <label className="field">
            <span>AI 生成回复</span>
            <textarea value={task?.reply_text ?? ""} readOnly />
          </label>
          <div className="actionGrid">
            <button className="primaryButton" disabled={!task || task.risk_level !== "low"} onClick={() => task && actions.approveReply(task.id)}><Send size={16} />批准发送</button>
            <button className="ghostButton"><Edit3 size={16} />改写</button>
            <button className="ghostButton" disabled={!task} onClick={() => task && actions.skipReply(task.id)}>跳过</button>
            <button className="dangerButton">标记高风险</button>
          </div>
        </>
      ) : (
        <EmptyState text="暂无待处理评论" />
      )}
    </div>
  );
}

function LeadTable({ leads }: { leads: Lead[] }) {
  return (
    <table className="dataTable">
      <thead><tr><th>用户</th><th>来源平台</th><th>意图</th><th>分数</th><th>私信状态</th><th>状态</th></tr></thead>
      <tbody>
        {leads.map((lead) => (
          <tr key={lead.id}>
            <td><strong>{lead.nickname || lead.external_user_id}</strong><small>{lead.external_user_id}</small></td>
            <td><ProviderBadge provider={lead.provider} /></td>
            <td><StatusPill value={lead.intent} /></td>
            <td>{lead.lead_score}</td>
            <td><StatusPill value={lead.private_message_status} /></td>
            <td><StatusPill value={lead.status} /></td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function Funnel({ leads }: { leads: Lead[] }) {
  const total = Math.max(leads.length, 1);
  const guided = leads.filter((item) => item.status === "guided" || item.status === "private_message_received").length;
  const received = leads.filter((item) => item.private_message_status === "received").length;
  return (
    <div className="funnel">
      {[
        ["评论", total, "100%"],
        ["引导私信", guided, `${Math.round((guided / total) * 100)}%`],
        ["私信沟通", received, `${Math.round((received / total) * 100)}%`],
        ["转化", 0, "0%"]
      ].map((item) => (
        <div className="funnelStep" key={item[0]}>
          <strong>{item[0]}</strong>
          <b>{item[1]}</b>
          <span>{item[2]}</span>
        </div>
      ))}
    </div>
  );
}

function LineChart({ compact = false }: { compact?: boolean }) {
  return (
    <svg className={compact ? "chart compact" : "chart"} viewBox="0 0 720 240" role="img">
      {[40, 80, 120, 160, 200].map((y) => <line key={y} x1="20" x2="700" y1={y} y2={y} />)}
      <polyline points="25,150 130,110 240,140 350,95 460,135 570,88 700,80" className="line blueLine" />
      <polyline points="25,180 130,125 240,170 350,118 460,165 570,126 700,155" className="line greenLine" />
      {["05-10", "05-11", "05-12", "05-13", "05-14", "05-15", "05-16"].map((label, index) => (
        <text key={label} x={28 + index * 110} y="228">{label}</text>
      ))}
    </svg>
  );
}

function Ranking() {
  return (
    <div className="ranking">
      {["客服助手", "知识问答助手", "数据分析助手", "文档写作助手", "代码助手"].map((name, index) => (
        <div key={name}>
          <span>{index + 1}</span>
          <Avatar name={name} />
          <strong>{name}</strong>
          <b>{(3287 - index * 431).toLocaleString()}</b>
          <small>{index === 4 ? "-3%" : `+${12 - index}%`}</small>
        </div>
      ))}
    </div>
  );
}

function RecentList({ items }: { items: string[] }) {
  const list = items.length ? items : ["客服助手", "知识问答助手", "数据分析助手", "文档写作助手"];
  return <div className="recentList">{list.map((item) => <div key={item}><Avatar name={item} /><span>{item}</span><small>更新于 14:30</small></div>)}</div>;
}

function ResourceBars() {
  return (
    <div className="resourceBars">
      {[
        ["模型调用（今日）", "28.54%", "blue"],
        ["存储空间", "45.6%", "green"],
        ["向量存储", "28.7%", "purple"],
        ["API 调用（今日）", "32.13%", "orange"]
      ].map(([label, value, tone]) => (
        <div key={label}>
          <span>{label}<b>{value}</b></span>
          <div className="progress"><span className={tone} style={{ width: value }} /></div>
        </div>
      ))}
    </div>
  );
}

function AnnouncementList() {
  return (
    <div className="announcements">
      {["系统版本更新公告", "平台维护通知", "新功能上线：智能体批量导入"].map((item, index) => (
        <div key={item}><strong>{item}</strong><span>2024-05-{15 - index}</span><p>优化评论和私信链路的处理效率...</p></div>
      ))}
    </div>
  );
}

function ProviderBadge({ provider }: { provider: string }) {
  return <span className={`providerBadge ${provider}`}>{provider === "douyin" ? "抖音" : "小红书"}</span>;
}

function StatusPill({ value }: { value: string }) {
  return <span className={`pill ${value}`}>{labelFor(value)}</span>;
}

function Detail({ label, value }: { label: string; value: string }) {
  return <div className="detail"><span>{label}</span><strong>{value}</strong></div>;
}

function Avatar({ name, large = false }: { name: string; large?: boolean }) {
  return <span className={large ? "avatar large" : "avatar"}>{(name || "A").slice(0, 1).toUpperCase()}</span>;
}

function EmptyState({ text }: { text: string }) {
  return <div className="emptyState"><Bot size={32} /><span>{text}</span></div>;
}

function titleFor(page: PageKey) {
  return {
    dashboard: "概览",
    comments: "评论工作台",
    inbox: "私信 Inbox",
    leads: "线索管理",
    rules: "自动化规则",
    accounts: "渠道账号"
  }[page];
}

function labelFor(value: string) {
  const labels: Record<string, string> = {
    pending: "待审批",
    manual_required: "需人工",
    approved: "已批准",
    sent: "已发送",
    skipped: "已跳过",
    failed: "失败",
    reply_created: "已生成",
    replied: "已回复",
    ignored: "已忽略",
    risk: "高风险",
    price: "价格咨询",
    signup: "报名预约",
    resource: "资料领取",
    purchase: "购买咨询",
    general: "高意向",
    unknown: "未知",
    active: "已授权",
    open: "进行中",
    handoff: "人工接管",
    awaiting_user: "待私信",
    received: "已私信",
    guided: "已引导",
    new: "新线索",
    enabled: "启用",
    disabled: "停用",
    启用: "启用"
  };
  return labels[value] ?? value;
}

function ruleToForm(rule?: ReplyRule): RuleInput {
  return {
    name: rule?.name ?? "价格咨询",
    provider: rule?.provider ?? "douyin",
    keywords: rule?.keywords ?? "价格，多少钱，费用，报价",
    intent: rule?.intent ?? "price",
    reply_template: rule?.reply_template ?? "可以的，私信我回复「价格」，我把详细信息发你～",
    priority: rule?.priority ?? 100,
    enabled: rule?.enabled ?? true
  };
}

function formatTime(value?: string) {
  if (!value) return "-";
  return new Date(value).toLocaleString("zh-CN", { month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit" });
}

function flowText(index: number) {
  return [
    "选择平台并完成账号绑定。",
    "系统安全保存授权信息。",
    "同步账号下的作品列表。",
    "获取作品评论数据并保持更新。"
  ][index];
}

createRoot(document.getElementById("root")!).render(<App />);

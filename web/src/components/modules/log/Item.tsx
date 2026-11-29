import { memo, useEffect, useMemo, useState, type CSSProperties } from 'react';
import { AlertCircle, ArrowDownToLine, ArrowRight, ArrowUpFromLine, Brain, Clock, Cpu, Database, DollarSign, Gauge, KeyRound, Loader2, Percent, Square, Zap } from 'lucide-react';
import { useTranslations } from 'use-intl';
import JsonView from '@uiw/react-json-view';
import { githubDarkTheme } from '@uiw/react-json-view/githubDark';
import { githubLightTheme } from '@uiw/react-json-view/githubLight';
import { useTheme } from '@/provider/theme';
import { type RelayLogOverview, useLogRequestBody, useLogResponseBody, useStopRequest } from '@/api/log';
import { useGroup } from '@/api/group';
import { Protocol } from '@/api/channel';
import { getModelIcon } from '@/lib/model-icons';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { cn } from '@/lib/utils';
import { CopyIconButton } from '@/components/common/CopyButton';
import { toast } from 'sonner';
import { MemberStatus, useRuntimeClock } from '@/components/modules/group/MemberStatus';
import { useMemberActions } from '@/components/modules/group/useMemberActions';
import { CooldownConfirmation } from '@/components/modules/group/CooldownConfirmation';
import {
    MorphingDialog,
    MorphingDialogTrigger,
    MorphingDialogContainer,
    MorphingDialogContent,
    MorphingDialogClose,
    MorphingDialogTitle,
    MorphingDialogDescription,
    useMorphingDialog,
} from '@/components/ui/morphing-dialog';

// formatTime 将后端 RFC3339 时间转换为本地时分秒。
function formatTime(value: string) {
    const date = new Date(value);
    if (Number.isNaN(date.getTime()) || date.getUTCFullYear() === 1) return '--';
    return date.toLocaleTimeString(undefined, {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hour12: false,
    });
}

// formatMilliseconds 将毫秒转换为以秒为单位的耗时文本。
function formatMilliseconds(value: number) {
    return `${(Math.max(0, value) / 1000).toFixed(2)}s`;
}

// formatRoundStartedAt 将服务端轮次开始时间格式化为本地时分秒.毫秒, 各部分固定补零。
function formatRoundStartedAt(value: string) {
    const date = new Date(value);
    if (Number.isNaN(date.getTime()) || date.getUTCFullYear() === 1) return '--:--:--.---';
    return `${date.toLocaleTimeString(undefined, {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hour12: false,
    })}.${String(date.getMilliseconds()).padStart(3, '0')}`;
}

// PROTOCOL_LABELS 是协议位值对应的界面标识, 与渠道页和分组页的授权标签同一套词。
// 键是单个协议位而非掩码组合: 日志记录的是本次请求与本轮上游各自实际使用的那一个协议。
const PROTOCOL_LABELS: Record<number, string> = {
    [Protocol.OpenAIChatCompletion]: 'Chat',
    [Protocol.OpenAIResponse]: 'Response',
    [Protocol.AnthropicMessage]: 'Message',
    [Protocol.GeminiContents]: 'Gemini',
};

function formatTargetChannel(channel: string, keyName?: string) {
    return keyName ? `${channel || '-'} · ${keyName}` : channel || '-';
}

// TargetChannel 在卡片、详情和历史轮次中展示同一名称格式；完整值可悬停或在详情中聚焦查看。
function TargetChannel({ channel, keyName, brandColor, focusable = true }: { channel: string; keyName?: string; brandColor?: string; focusable?: boolean }) {
    const t = useTranslations('log.card');
    const target = formatTargetChannel(channel, keyName);
    return (
        <Tooltip>
            <TooltipTrigger asChild>
                <span
                    tabIndex={focusable ? 0 : undefined}
                    title={target}
                    aria-label={t('targetChannelKey', { target })}
                    className="inline-flex min-w-0 max-w-full shrink items-center rounded-md px-1.5 text-xs font-semibold outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    style={brandColor ? { backgroundColor: `${brandColor}15`, color: brandColor } : undefined}
                >
                    <span className="truncate">{target}</span>
                </span>
            </TooltipTrigger>
            <TooltipContent className="z-[110] max-w-[min(28rem,calc(100vw-2rem))] wrap-anywhere">
                {target}
            </TooltipContent>
        </Tooltip>
    );
}

// 卡片和详情共用指标顺序；按实际容器宽度切换 11 列或 4/5/2 分组。
function LogMetrics({ log, now, brandColor, variant }: { log: RelayLogOverview; now: number; brandColor: string; variant: 'card' | 'footer' }) {
    const t = useTranslations('log.card.metrics');
    const cachedTokens = log.usage.prompt_tokens_details?.cached_tokens ?? 0;
    // 缓存率取输入缓存占全部输入 Token 的比例, 无输入时为零。
    const cacheRate = log.usage.prompt_tokens > 0 ? Math.round((cachedTokens / log.usage.prompt_tokens) * 100) : 0;
    // 请求进行中显示实时总耗时; 结束后只显示实际响应阶段耗时, 提交前结束时回退到总耗时。
    const requestActive = log.status === 'running' || log.status === 'committed';
    const elapsedMs = requestActive
        ? now - new Date(log.started_at).getTime()
        : log.duration / 1_000_000;
    const responseMs = (log.stream_duration || log.response_duration) / 1_000_000;
    const duration = formatMilliseconds(!requestActive && responseMs > 0 ? responseMs : elapsedMs);
    // 首字时间仅流式响应存在, 非流式或尚未提交时留空。
    const firstToken = log.first_token_duration > 0 ? formatMilliseconds(log.first_token_duration / 1_000_000) : '-';
    // 请求进行中使用同一份服务端快照中的字符数和流式传输时长, 结束后改用最终 Token 数。
    const outputCount = requestActive ? log.output_chars : log.usage.completion_tokens;
    const outputSpeed = responseMs > 0 ? outputCount / (responseMs / 1000) : 0;
    const outputSpeedUnit = requestActive ? 'c/s' : 't/s';
    const metrics = [
        { key: 'time', label: t('time'), Icon: Clock, iconClassName: 'text-inherit', iconStyle: { color: brandColor } as CSSProperties, value: formatTime(log.started_at), cellClassName: 'col-span-5' },
        { key: 'apiKey', label: t('apiKey'), Icon: KeyRound, iconClassName: 'text-orange-500', value: log.api_key_name || '-', cellClassName: 'col-span-5' },
        { key: 'firstToken', label: t('firstToken'), Icon: Zap, iconClassName: 'text-amber-500', value: firstToken, cellClassName: 'col-span-5' },
        { key: 'duration', label: t('duration'), Icon: Cpu, iconClassName: 'text-blue-500', value: duration, cellClassName: 'col-span-5' },
        { key: 'prompt', label: t('prompt'), Icon: ArrowDownToLine, iconClassName: 'text-green-500', value: (log.usage.prompt_tokens - cachedTokens).toLocaleString(), cellClassName: 'col-span-4' },
        { key: 'cached', label: t('cached'), Icon: Database, iconClassName: 'text-cyan-500', value: cachedTokens.toLocaleString(), cellClassName: 'col-span-4' },
        { key: 'cacheRate', label: t('cacheRate'), Icon: Percent, iconClassName: 'text-teal-500', value: `${cacheRate}%`, cellClassName: 'col-span-4' },
        { key: 'completion', label: t(requestActive ? 'outputEstimate' : 'completion'), Icon: ArrowUpFromLine, iconClassName: 'text-purple-500', value: outputCount.toLocaleString(), cellClassName: 'col-span-4' },
        { key: 'cacheWrite', label: t('cacheWrite'), Icon: Database, iconClassName: 'text-orange-500', value: (log.usage.prompt_tokens_details?.write_cached_tokens ?? 0).toLocaleString(), cellClassName: 'col-span-4' },
        { key: 'speed', label: t('speed'), Icon: Gauge, iconClassName: 'text-sky-500', value: outputSpeed > 0 ? `${outputSpeed.toFixed(0)}${outputSpeedUnit}` : '-', cellClassName: 'col-span-10' },
        { key: 'cost', label: t('cost'), Icon: DollarSign, iconClassName: 'text-emerald-500', value: log.cost.toFixed(6), cellClassName: 'col-span-10' },
    ];

    return (
        <div className="@container/log-metrics w-full min-w-0">
            <div className="grid grid-cols-20 gap-x-2 gap-y-2 text-xs tabular-nums text-muted-foreground @min-[880px]/log-metrics:grid-cols-11">
                {metrics.map((metric) => (
                    <Tooltip key={metric.key}>
                        <TooltipTrigger asChild>
                            <div
                                tabIndex={variant === 'footer' ? 0 : undefined}
                                title={`${metric.label}: ${metric.value}`}
                                aria-label={`${metric.label}: ${metric.value}`}
                                className={cn('flex min-w-0 items-center gap-1 rounded-sm outline-none focus-visible:ring-2 focus-visible:ring-ring @min-[880px]/log-metrics:col-span-1', metric.cellClassName)}
                            >
                                <metric.Icon aria-hidden="true" className={cn('size-3.5 shrink-0', metric.iconClassName)} style={metric.iconStyle} />
                                <span className="min-w-0 truncate">{metric.value}</span>
                            </div>
                        </TooltipTrigger>
                        <TooltipContent className="z-[110] max-w-[min(28rem,calc(100vw-2rem))] wrap-anywhere">
                            {metric.label}: {metric.value}
                        </TooltipContent>
                    </Tooltip>
                ))}
            </div>
        </div>
    );
}

// ObservedRound 保存弹窗打开期间观察到的一轮上游请求状态。
interface ObservedRound {
    round: number; // 当前请求内递增的轮次序号。
    channel: string; // 本轮实际请求的渠道名称。
    channelKeyName?: string; // 本轮开始时的 Key 名称快照, 不从当前分组配置反推。
    error: string; // 本轮最近一次上游错误。
    sending: boolean; // 本轮是否仍在等待上游响应。
    startedAt: string; // 服务端记录的本轮开始时间。
}

// JsonContent 渲染请求或响应正文, 能解析为 JSON 时使用折叠视图, 否则按纯文本展示。
function JsonContent({ content, fallbackText }: { content: string | object | undefined; fallbackText: string }) {
    const { resolvedTheme } = useTheme();

    const parsed = useMemo(() => {
        if (content === undefined || content === '') return null;
        if (typeof content !== 'string') return { isJson: true, data: content };
        try {
            return { isJson: true, data: JSON.parse(content) as object };
        } catch {
            return { isJson: false, data: content };
        }
    }, [content]);

    if (!parsed) {
        return (
            <pre className="p-4 text-xs text-muted-foreground whitespace-pre-wrap wrap-break-word leading-relaxed">
                {fallbackText}
            </pre>
        );
    }

    if (!parsed.isJson) {
        return (
            <pre className="p-4 text-xs text-muted-foreground whitespace-pre-wrap wrap-break-word font-mono leading-relaxed animate-in fade-in duration-200">
                {parsed.data as string}
            </pre>
        );
    }

    return (
        <div className="p-4 animate-in fade-in duration-200">
            <JsonView
                value={parsed.data as object}
                style={{
                    ...(resolvedTheme === 'dark' ? githubDarkTheme : githubLightTheme),
                    fontSize: '12px',
                    fontFamily: 'ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, monospace',
                    backgroundColor: 'transparent',
                }}
                displayDataTypes={false}
                displayObjectSize={false}
                collapsed={false}
            />
        </div>
    );
}

// LogDetail 渲染日志详情弹窗内容, 仅在弹窗打开期间挂载, 由此避免列表中的卡片持有详情查询和状态。
function LogDetail({ log, now }: { log: RelayLogOverview; now: number }) {
    const t = useTranslations('log.card');
    const groupT = useTranslations('group');
    const statusT = useTranslations('log.status');
    const [leftTab, setLeftTab] = useState<'request' | 'group'>('group');
    const [rounds, setRounds] = useState<ObservedRound[]>([]);
    const [observedRoundKey, setObservedRoundKey] = useState(''); // observedRoundKey 是已记入 rounds 的最近一次日志快照, 用于跳过重复渲染。
    const [detailReady, setDetailReady] = useState(false); // 展开动画结束后才允许加载详情数据。
    const requestBody = useLogRequestBody(log.id, log.started_at, detailReady && leftTab === 'request');
    const responseBody = useLogResponseBody(log.id, log.started_at, detailReady && log.status === 'success');
    const { data: activeGroup } = useGroup(log.group_id, detailReady, detailReady);
    const stopRequest = useStopRequest();
    const memberNow = useRuntimeClock(activeGroup);
    const memberActions = useMemberActions(activeGroup, memberNow, async (cleared) => {
        // Capture the original request round at the click. Interrupt validates it
        // again after selection; a completed round or committed stream is safe.
        if (log.sending) await stopRequest.mutateAsync({ requestId: log.id, round: log.round });
        toast.success(cleared ? t('channelCleared') : t('channelChanged'));
    });
    const actualModel = log.target_model || log.model;
    const { Icon, className: iconClassName, color: brandColor } = getModelIcon(actualModel);
    const errorText = log.error ?? '';
    const lastErrorText = log.last_error ?? '';
    const requestFailed = log.status === 'failed' || log.status === 'canceled';
    const responseCommitted = log.status === 'committed';
    const requestActive = log.status === 'running' || responseCommitted;
    const showRounds = log.status === 'running' || (requestFailed && rounds.length > 0);
    const isWaitingForSelection = log.status === 'running' && !log.sending && activeGroup?.mode === 'manual' && activeGroup.runtime.current_item_id === 0; // isWaitingForSelection 表示手动模式请求正等待选择渠道。

    // 让弹窗先完成展开动画, 避免详情请求及其状态更新占用动画起步帧。
    useEffect(() => {
        const timer = window.setTimeout(() => setDetailReady(true), 600);
        return () => window.clearTimeout(timer);
    }, []);

    // 按轮次记录本次打开期间观察到的上游请求状态, 最新一轮排在最前。
    // 轮次来自逐次推送的日志, 需在渲染期比对已记录的快照累积, 不能仅由当前 log 推导。
    const roundKey = log.round === 0 ? '' : JSON.stringify([log.round, log.target_channel, log.target_channel_key_name, log.target_protocol, log.sending, errorText]);
    if (roundKey !== '' && roundKey !== observedRoundKey) {
        setObservedRoundKey(roundKey);
        setRounds((current) => {
            const previous = current.find((item) => item.round === log.round);
            const selectedNext = !log.sending && log.target_protocol === 0;
            if (!previous && (selectedNext || (!log.sending && !errorText))) return current;
            const startedAt = previous?.startedAt ?? log.round_started_at;
            // selectMember 会先更换目标、清空 Key/错误, 下一次 startRound 才递增轮次。
            // 在这个间隙即使请求取消或失败, 已观察的轮次仍保留名称和失败快照。
            return [
                {
                    round: log.round,
                    channel: previous?.channel ?? log.target_channel,
                    channelKeyName: selectedNext && previous ? previous.channelKeyName : log.target_channel_key_name,
                    error: selectedNext && previous ? previous.error : errorText || previous?.error || '',
                    sending: log.sending,
                    startedAt,
                },
                ...current.filter((item) => item.round !== log.round),
            ];
        });
    }

    return (
        <MorphingDialogContent className="relative w-[calc(100vw-2rem)] md:w-[80vw] bg-card text-card-foreground px-4 sm:px-6 py-4 rounded-3xl h-[calc(100vh-2rem)] flex flex-col overflow-hidden">
            <MorphingDialogClose className="top-4 right-5 text-muted-foreground hover:text-foreground transition-colors" />
            <MorphingDialogTitle className="flex shrink-0 flex-wrap items-center gap-2 mb-3 pr-8 text-sm">
                <span className="flex min-w-0 max-w-full items-center gap-2 w-full md:w-auto">
                    <Icon aria-hidden="true" className={cn('hidden shrink-0 md:block', iconClassName)} width={28} height={28} />
                    <span className="shrink-0 text-xs text-muted-foreground/70">{PROTOCOL_LABELS[log.protocol] ?? '-'}</span>
                    <span className="min-w-0 truncate font-semibold text-card-foreground" title={log.model}>{log.model || t('unknownModel')}</span>
                    {log.reasoning_effort && (
                        <span className="flex min-w-0 max-w-24 shrink-0 items-center gap-1 text-xs text-muted-foreground/70" title={log.reasoning_effort}>
                            <Brain aria-hidden="true" className="size-3.5 shrink-0" />
                            <span className="truncate">{log.reasoning_effort}</span>
                        </span>
                    )}
                    {log.status === 'running' || responseCommitted
                        ? <Loader2 className={cn('size-3.5 animate-spin', log.status === 'committed' ? 'text-green-500' : log.round > 1 ? 'text-red-500' : 'text-muted-foreground/50')} />
                        : <ArrowRight className="size-3.5 text-muted-foreground/50" />}
                </span>
                <span className="flex min-w-0 max-w-full items-center gap-2 w-full md:w-auto">
                    <span className="shrink-0 text-xs text-muted-foreground/70">{PROTOCOL_LABELS[log.target_protocol] ?? '-'}</span>
                    <TargetChannel channel={log.target_channel} keyName={log.target_channel_key_name} brandColor={brandColor} />
                    <span className="min-w-0 truncate text-muted-foreground" title={actualModel}>{actualModel}</span>
                </span>
            </MorphingDialogTitle>

            <MorphingDialogDescription className="flex-1 min-h-0">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4 h-full min-h-0">
                    <div className="flex flex-col rounded-2xl border border-border bg-muted/30 overflow-hidden min-h-0">
                        <div className="flex h-10 shrink-0 items-center gap-2 border-b border-border bg-muted/50 pl-1 pr-3 md:pr-4">
                            <Tabs value={leftTab} onValueChange={(value) => setLeftTab(value as 'request' | 'group')}>
                                <TabsList variant="text" className="p-0">
                                    <TabsTrigger value="group" className="pr-0">
                                        {t('group')}
                                    </TabsTrigger>
                                    <span aria-hidden="true" className="mx-1 inline-flex h-full -translate-y-px items-center text-sm font-medium leading-none text-muted-foreground/50">/</span>
                                    <TabsTrigger value="request" className="pl-0">
                                        {t('requestContent')}
                                    </TabsTrigger>
                                </TabsList>
                            </Tabs>
                            {leftTab === 'request' && (
                                <Badge variant="secondary" className="ml-auto text-xs">
                                    {(log.usage.prompt_tokens - (log.usage.prompt_tokens_details?.cached_tokens ?? 0)).toLocaleString()} {t('tokens')}
                                </Badge>
                            )}
                        </div>
                        <div className="flex-1 overflow-auto min-h-0">
                            {!detailReady ? (
                                <div className="flex h-full items-center justify-center">
                                    <Loader2 className="size-5 animate-spin text-muted-foreground" />
                                </div>
                            ) : leftTab === 'request' ? (
                                requestBody.isLoading ? (
                                    <div className="flex h-full items-center justify-center">
                                        <Loader2 className="size-5 animate-spin text-muted-foreground" />
                                    </div>
                                ) : requestBody.error ? (
                                    <div className="flex h-full flex-col items-center justify-center gap-2 px-4 text-xs text-destructive">
                                        <AlertCircle className="size-5" />
                                        <span>{t('detailUnavailable')}</span>
                                    </div>
                                ) : (
                                    <JsonContent content={requestBody.data} fallbackText={t('noRequestContent')} />
                                )
                            ) : !activeGroup ? (
                                <div className="flex h-full items-center justify-center px-4 text-xs text-muted-foreground">
                                    {t('groupUnavailable')}
                                </div>
                            ) : !activeGroup.items.length ? (
                                <div className="flex h-full items-center justify-center px-4 text-xs text-muted-foreground">
                                    {t('noGroupItems')}
                                </div>
                            ) : (
                                <div className="divide-y divide-border" data-member-list tabIndex={-1}>
                                    {activeGroup.items.map((item) => {
                                        const { Icon: ItemIcon, className: itemIconClassName } = getModelIcon(item.model_name);
                                        const itemCurrent = activeGroup.runtime.current_item_id === item.id;
                                        const confirming = memberActions.confirmation?.itemId === item.id;
                                        return (
                                            <div key={item.id} className="@container/member grid grid-cols-[minmax(0,max-content)_minmax(auto,1fr)_auto] items-center gap-x-2.5">
                                                <button
                                                    type="button"
                                                    aria-pressed={itemCurrent}
                                                    aria-expanded={activeGroup.mode === 'failover' ? confirming : undefined}
                                                    aria-controls={confirming ? memberActions.confirmationId : undefined}
                                                    aria-busy={memberActions.pending?.itemId === item.id || undefined}
                                                    disabled={(!item.available && !(activeGroup.mode === 'manual' && itemCurrent)) || memberActions.pending !== null || stopRequest.isPending}
                                                    title={!item.available ? groupT('route.unavailable') : undefined}
                                                    onClick={(event) => { event.stopPropagation(); void memberActions.activate(item.id, event.currentTarget); }}
                                                    className="col-span-full col-start-1 row-start-1 grid min-w-0 grid-cols-subgrid items-center rounded-lg px-3 py-2.5 text-left text-xs transition-colors hover:bg-muted/50 disabled:cursor-default disabled:hover:bg-transparent"
                                                >
                                                    <span className="col-start-1 flex min-w-0 items-center gap-2.5">
                                                        <ItemIcon aria-hidden="true" className={cn('shrink-0', itemIconClassName)} width={20} height={20} />
                                                        <span className="min-w-0">
                                                            <span className="block truncate font-semibold text-foreground">
                                                                {item.model_name}
                                                            </span>
                                                            <span className="block truncate text-[11px] text-muted-foreground">
                                                                {item.key_name ? `${item.channel_name} · ${item.key_name}` : item.channel_name}
                                                            </span>
                                                        </span>
                                                    </span>
                                                    <span className="col-start-3 flex items-center justify-self-end gap-1">
                                                        <MemberStatus group={activeGroup} itemId={item.id} now={memberNow} active={itemCurrent} compact={confirming} />
                                                        {memberActions.pending?.itemId === item.id && !confirming && <Loader2 className="size-3.5 animate-spin" aria-hidden="true" />}
                                                    </span>
                                                </button>
                                                {confirming && <CooldownConfirmation actions={memberActions} now={memberNow} />}
                                            </div>
                                        );
                                    })}
                                </div>
                            )}
                        </div>
                    </div>

                    <div className="flex flex-col rounded-2xl border border-border bg-muted/30 overflow-hidden min-h-0">
                        <div className="flex min-h-10 shrink-0 flex-wrap items-center gap-2 border-b border-border bg-muted/50 px-3 py-2 md:px-4">
                            <span className="text-sm font-medium text-card-foreground">
                                {isWaitingForSelection ? t('waitingChannelSelection') : showRounds ? t('retryDetails') : requestFailed ? t('errorInfo') : t('responseContent')}
                            </span>
                            <div className="ml-auto flex max-w-full flex-wrap items-center justify-end gap-2">
                                {log.status === 'running' && log.sending && activeGroup?.mode === 'manual' && (
                                    <button
                                        type="button"
                                        disabled={stopRequest.isPending}
                                        onClick={async () => {
                                            try {
                                                await stopRequest.mutateAsync({ requestId: log.id, round: log.round });
                                            } catch (cause) {
                                                toast.error(t('stopFailed'), { description: cause instanceof Error ? cause.message : undefined });
                                            }
                                        }}
                                        className="flex items-center gap-1.5 rounded-md px-2 py-1 text-xs text-destructive transition-colors hover:bg-destructive/10 disabled:opacity-50"
                                    >
                                        {stopRequest.isPending ? <Loader2 className="size-3.5 animate-spin" /> : <Square className="size-3.5" />}
                                        {t('stopRound')}
                                    </button>
                                )}
                                {requestActive && (
                                    <button
                                        type="button"
                                        disabled={stopRequest.isPending}
                                        onClick={async () => {
                                            try {
                                                await stopRequest.mutateAsync({ requestId: log.id });
                                            } catch (cause) {
                                                toast.error(t('cancelFailed'), { description: cause instanceof Error ? cause.message : undefined });
                                            }
                                        }}
                                        className="flex items-center gap-1.5 rounded-md px-2 py-1 text-xs text-destructive transition-colors hover:bg-destructive/10 disabled:opacity-50"
                                    >
                                        {stopRequest.isPending ? <Loader2 className="size-3.5 animate-spin" /> : <Square className="size-3.5" />}
                                        {t('cancelRequest')}
                                    </button>
                                )}
                                {!requestFailed && !(log.status === 'running' && log.sending && activeGroup?.mode === 'manual') && (
                                    <Badge variant="secondary" className="text-xs">
                                        {responseCommitted
                                            ? statusT('committed')
                                            : `${log.usage.completion_tokens.toLocaleString()} ${t('tokens')}`}
                                    </Badge>
                                )}
                            </div>
                        </div>
                        {lastErrorText && (lastErrorText !== errorText || log.status === 'running') && (
                            <div className="max-h-28 shrink-0 overflow-auto border-b border-destructive/15 bg-destructive/5 px-3 py-2.5">
                                <div className="mb-1 flex items-center gap-2 text-xs font-medium text-destructive">
                                    <span>{t('lastError')}</span>
                                    <CopyIconButton
                                        text={lastErrorText}
                                        className="ml-auto rounded-md p-1 text-destructive/60 hover:bg-destructive/10 hover:text-destructive transition-colors"
                                        copyIconClassName="size-3.5"
                                        checkIconClassName="size-3.5"
                                    />
                                </div>
                                <p className="whitespace-pre-wrap wrap-break-word text-[11px] leading-relaxed text-destructive/90">
                                    {lastErrorText}
                                </p>
                            </div>
                        )}
                        <div className="min-h-0 flex-1 overflow-auto">
                            {!detailReady ? (
                                <div className="flex h-full items-center justify-center">
                                    <Loader2 className="size-5 animate-spin text-muted-foreground" />
                                </div>
                            ) : isWaitingForSelection ? (
                                <div className="flex h-full items-center justify-center gap-2 text-xs text-muted-foreground">
                                    <Loader2 className="size-4 animate-spin" />
                                    {t('waitingChannelSelection')}
                                </div>
                            ) : showRounds ? (
                                rounds.length ? (
                                    <div className="divide-y divide-border">
                                        {rounds.map((round) => (
                                            <div key={round.round} className="flex flex-col gap-1.5 px-3 py-2.5 text-xs">
                                                <div className="flex min-w-0 flex-wrap items-center gap-2">
                                                    <span className="shrink-0 tabular-nums text-muted-foreground">{formatRoundStartedAt(round.startedAt)}</span>
                                                    <span className="shrink-0 text-muted-foreground">{t('retryIndex', { index: round.round })}</span>
                                                    <span className="min-w-0 flex-1 text-foreground">
                                                        <TargetChannel channel={round.channel} keyName={round.channelKeyName} />
                                                    </span>
                                                    {round.sending ? (
                                                        <Loader2 className="ml-auto size-3.5 shrink-0 animate-spin text-muted-foreground" />
                                                    ) : round.error ? (
                                                        <CopyIconButton
                                                            text={round.error}
                                                            className="ml-auto p-1 rounded-md text-destructive/60 hover:text-destructive hover:bg-destructive/10 transition-colors"
                                                            copyIconClassName="size-3.5"
                                                            checkIconClassName="size-3.5"
                                                        />
                                                    ) : null}
                                                </div>
                                                {round.error && (
                                                    <div className="text-[11px] leading-relaxed text-destructive/90 whitespace-pre-wrap wrap-break-word">
                                                        {round.error}
                                                    </div>
                                                )}
                                            </div>
                                        ))}
                                    </div>
                                ) : (
                                    <div className="flex h-full items-center justify-center gap-2 text-xs text-muted-foreground">
                                        <Loader2 className="size-4 animate-spin" />
                                        {t('waitingResponse')}
                                    </div>
                                )
                            ) : responseCommitted ? (
                                <div className="flex h-full items-center justify-center gap-2 text-xs text-muted-foreground">
                                    <Loader2 className="size-4 animate-spin" />
                                    {t('responseStreaming')}
                                </div>
                            ) : requestFailed ? (
                                <JsonContent content={errorText} fallbackText={t('noResponseContent')} />
                            ) : responseBody.isLoading ? (
                                <div className="flex h-full items-center justify-center">
                                    <Loader2 className="size-5 animate-spin text-muted-foreground" />
                                </div>
                            ) : responseBody.error ? (
                                <div className="flex h-full flex-col items-center justify-center gap-2 px-4 text-xs text-destructive">
                                    <AlertCircle className="size-5" />
                                    <span>{t('detailUnavailable')}</span>
                                </div>
                            ) : (
                                <JsonContent content={responseBody.data} fallbackText={t('noResponseContent')} />
                            )}
                        </div>
                    </div>
                </div>
            </MorphingDialogDescription>

            <div className="w-full shrink-0 pt-4 mt-auto">
                <LogMetrics log={log} now={now} brandColor={brandColor} variant="footer" />
            </div>
        </MorphingDialogContent>
    );
}

// LogCardBody 渲染日志概览卡片, 并在弹窗打开时挂载详情面板。
function LogCardBody({ log }: { log: RelayLogOverview }) {
    const t = useTranslations('log.card');
    const statusT = useTranslations('log.status');
    const { isOpen } = useMorphingDialog();
    const [now, setNow] = useState(() => Date.now());
    const actualModel = log.target_model || log.model;
    const { Icon, className: iconClassName, color: brandColor } = getModelIcon(actualModel);
    const requestRunning = log.status === 'running' || log.status === 'committed';
    const requestFailed = log.status === 'failed' || log.status === 'canceled';
    const errorText = log.error ?? '';
    const hasRetryTelemetry = log.retry_count !== undefined
        || log.attempt !== undefined
        || log.attempt_limit !== undefined
        || log.retrying !== undefined
        || log.error_count !== undefined
        || log.next_retry_at !== undefined
        || log.channel_status !== undefined;
    const nextRetrySeconds = log.next_retry_at && log.next_retry_at > 0
        ? Math.max(0, Math.ceil((log.next_retry_at - now) / 1000))
        : null;
    const nextRetryCountdown = nextRetrySeconds === null
        ? null
        : nextRetrySeconds < 60
            ? t('retryCountdownSeconds', { seconds: nextRetrySeconds })
            : t('retryCountdownMinutes', {
                minutes: Math.floor(nextRetrySeconds / 60),
                seconds: nextRetrySeconds % 60,
            });

    // 仅在请求进行中或弹窗打开时按 500ms 刷新, 避免已完成日志持续触发重渲染。
    useEffect(() => {
        if (!requestRunning && !isOpen) return;
        const timer = window.setInterval(() => setNow(Date.now()), 500);
        return () => window.clearInterval(timer);
    }, [isOpen, requestRunning]);

    return (
        <>
            <MorphingDialogTrigger
                aria-label={t('openDetails', { model: log.model || t('unknownModel') })}
                className={cn(
                    "rounded-3xl border bg-card w-full text-left",
                    requestFailed ? "border-destructive/40" : "border-border",
                )}
            >
                <div className={cn("p-4 grid grid-cols-[auto_1fr] gap-4", requestFailed ? "items-start" : "items-center")}>
                    <Icon aria-hidden="true" className={cn('hidden md:block', iconClassName)} width={40} height={40} />
                    <div className="min-w-0 flex flex-col gap-3 col-span-2 md:col-span-1">
                        <div className="flex flex-wrap items-center gap-x-2 gap-y-1 min-w-0 text-sm">
                            <span className="flex w-full min-w-0 max-w-full items-center gap-2 md:w-auto">
                                <span className="shrink-0 text-xs text-muted-foreground/70"><span className="md:hidden">{PROTOCOL_LABELS[log.protocol]?.charAt(0) ?? '-'}</span><span className="hidden md:inline">{PROTOCOL_LABELS[log.protocol] ?? '-'}</span></span>
                                <span className="font-semibold text-card-foreground truncate">
                                    {log.model || t('unknownModel')}
                                </span>
                                {log.reasoning_effort && (
                                    <span className="flex min-w-0 max-w-24 shrink-0 items-center gap-1 text-xs text-muted-foreground/70" title={log.reasoning_effort}>
                                        <Brain aria-hidden="true" className="size-3.5 shrink-0" />
                                        <span className="truncate">{log.reasoning_effort}</span>
                                    </span>
                                )}
                                {requestRunning
                                    ? <Loader2 className={cn('size-3.5 shrink-0 animate-spin', log.status === 'committed' ? 'text-green-500' : log.round > 1 ? 'text-red-500' : 'text-muted-foreground/50')} />
                                    : <ArrowRight className="size-3.5 shrink-0 text-muted-foreground/50" />}
                            </span>
                            <span className="flex w-full min-w-0 max-w-full items-center gap-2 md:w-auto">
                                <span className="shrink-0 text-xs text-muted-foreground/70"><span className="md:hidden">{PROTOCOL_LABELS[log.target_protocol]?.charAt(0) ?? '-'}</span><span className="hidden md:inline">{PROTOCOL_LABELS[log.target_protocol] ?? '-'}</span></span>
                                <TargetChannel channel={log.target_channel} keyName={log.target_channel_key_name} brandColor={brandColor} focusable={false} />
                                <span className="text-muted-foreground truncate">
                                    {actualModel}
                                </span>
                            </span>
                        </div>
                        <LogMetrics log={log} now={now} brandColor={brandColor} variant="card" />
                        {hasRetryTelemetry && (
                            <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5 border-t border-border/60 pt-2 text-xs tabular-nums text-muted-foreground">
                                {(log.attempt !== undefined || log.attempt_limit !== undefined) && (
                                    <span>
                                        {t('attempts', {
                                            count: log.attempt?.toLocaleString() ?? '-',
                                            limit: log.attempt_limit === 0
                                                ? t('unlimited')
                                                : log.attempt_limit?.toLocaleString() ?? '-',
                                        })}
                                    </span>
                                )}
                                {log.retry_count !== undefined && (
                                    <span>{t('retryCount', { count: log.retry_count.toLocaleString() })}</span>
                                )}
                                {log.error_count !== undefined && (
                                    <span>{t('channelErrorCount', { count: log.error_count.toLocaleString() })}</span>
                                )}
                                <Badge variant="secondary" className="px-1.5 py-0 text-xs">
                                    {t('requestStatus', { status: statusT(log.status) })}
                                </Badge>
                                {log.channel_status && (
                                    <Badge
                                        variant="secondary"
                                        className={cn(
                                            'px-1.5 py-0 text-xs',
                                            log.channel_status === 'normal' && 'text-emerald-600 dark:text-emerald-400',
                                            log.channel_status === 'waiting' && 'text-amber-600 dark:text-amber-400',
                                            log.channel_status === 'error' && 'text-destructive',
                                        )}
                                    >
                                        {t(`channelStatus.${log.channel_status}`)}
                                    </Badge>
                                )}
                                {log.retrying && (
                                    <span className="text-amber-600 dark:text-amber-400">
                                        {t('retryWaiting')}
                                        {nextRetryCountdown !== null && ` · ${t('nextRetry', { time: nextRetryCountdown })}`}
                                    </span>
                                )}
                            </div>
                        )}
                        {requestFailed && errorText && (
                            <div className="p-2.5 rounded-xl bg-destructive/10 border border-destructive/20 overflow-hidden">
                                <p className="text-xs text-destructive line-clamp-2 whitespace-pre-line">{errorText}</p>
                            </div>
                        )}
                    </div>
                </div>
            </MorphingDialogTrigger>

            <MorphingDialogContainer>
                <LogDetail log={log} now={now} />
            </MorphingDialogContainer>
        </>
    );
}

// LogCard 展示一条日志概览, 并在弹窗打开时加载详情。
export const LogCard = memo(function LogCard({ log }: { log: RelayLogOverview }) {
    return (
        <MorphingDialog>
            <LogCardBody log={log} />
        </MorphingDialog>
    );
});

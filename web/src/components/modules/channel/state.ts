import { ProtocolAll, ProtocolLegacy, type ChannelDetail } from '@/api/channel';
import { cloneCooldownRules, type CooldownRule } from '@/api/cooldown';

// ChannelFormState 是渠道表单的全部可编辑内容。
// 全按名称组织而不存主键: 后端凭据与模型都按名称匹配增删改, 而新建渠道和新加模型时主键尚不存在。
export type ChannelFormState = {
    name: string;
    dialect: ChannelDetail['dialect'];
    base_url: string;
    merge_v1_path: boolean;
    enabled: boolean;
    follow_global_auto_update: boolean;
    max_concurrency: number;
    allowed_protocols: number;
    proxy: boolean;
    openai_chat_completion_path: string;
    openai_response_path: string;
    anthropic_message_path: string;
    keys: { name: string; key: string; enabled: boolean }[];
    models: string[];
    grants: Map<string, number>; // 键为 grantKey(模型名, 凭据名), 值为 Protocol 位掩码。
    custom_header: ChannelDetail['custom_header'];
    custom_header_model_only: boolean;
    channel_proxy: string;
    param_override: string;
    match_regex: string;
    cooldown_rules: CooldownRule[];
    strip_responses_history: boolean;
};

// grantKey 生成授权在状态里的键; 分隔符取 \0, 模型名与凭据名都不会含它。
export function grantKey(modelName: string, keyName: string) {
    return `${modelName}\0${keyName}`;
}

// 协议开关为空时沿用旧渠道的全协议默认值。
export function normalizeAllowedProtocols(protocols: number) {
    return (protocols & ProtocolAll) || ProtocolLegacy;
}

// 用主机名去掉最后一段域名后缀作为默认名称，端口、路径和凭据不参与命名。
export function channelNameFromURL(baseURL: string) {
    try {
        const url = new URL(baseURL.trim());
        if (url.protocol !== 'http:' && url.protocol !== 'https:') return '';
        const hostname = url.hostname.replace(/\.$/, '');
        // IP 地址和单段主机名没有可移除的域名后缀。
        if (hostname.includes(':') || /^\d+(\.\d+){3}$/.test(hostname)) return hostname;
        const suffix = hostname.lastIndexOf('.');
        return suffix > 0 ? hostname.slice(0, suffix) : hostname;
    } catch {
        return '';
    }
}

export function mergeV1ForBaseURL(baseURL: string, saved?: ChannelDetail) {
    try {
        const value = baseURL.trim();
        const prefix = new URL(value).pathname.replace(/\/+$/, '');
        const needsPathJoin = prefix.endsWith('/v1') || /[?#]/.test(value);
        const withoutTrailingSlashes = (raw: string) => raw.replace(/^[^?#]+/, prefix => prefix.replace(/\/+$/, ''));
        return !value.endsWith('##') && needsPathJoin && (!saved || saved.merge_v1_path
            || withoutTrailingSlashes(value) !== withoutTrailingSlashes(saved.base_url));
    } catch {
        return false;
    }
}

type ProtocolPathField = 'openai_chat_completion_path' | 'openai_response_path' | 'anthropic_message_path';

export function effectiveProtocolPath(state: ChannelFormState, field: ProtocolPathField | 'gemini') {
    if (field === 'gemini') {
        let prefix = '';
        try {
            prefix = new URL(state.base_url.trim()).pathname.replace(/\/+$/, '');
        } catch { /* Use the default path while the URL is being entered. */ }
        const versioned = /\/v1(?:beta)?$/.test(prefix) ? prefix : prefix + '/v1beta';
        return versioned + '/models/{model}:generateContent · ' + versioned + '/models/{model}:streamGenerateContent?alt=sse';
    }
    const endpoint = state[field];
    const base = state.base_url.trim();
    try {
        if (!state.merge_v1_path) {
            // 旧版转换器支持用 ## 指定 OpenAI 请求的完整 URL。
            if (base.endsWith('##') && field !== 'anthropic_message_path') return new URL(base.slice(0, -2)).pathname;
            return new URL(base.replace(/#$/, '').replace(/\/+$/, '') + endpoint).pathname;
        }
        const prefix = new URL(base).pathname.replace(/\/+$/, '');
        const pathname = endpoint.split(/[?#]/, 1)[0];
        return (/^\/v1(?:\/|$)/.test(pathname) ? prefix.replace(/\/v1$/, '') : prefix) + pathname;
    } catch {
        return endpoint.split(/[?#]/, 1)[0];
    }
}

export const emptyFormState: ChannelFormState = {
    name: '',
    dialect: 'generic',
    base_url: '',
    merge_v1_path: false,
    enabled: true,
    follow_global_auto_update: true,
    max_concurrency: 0,
    allowed_protocols: ProtocolLegacy,
    proxy: false,
    openai_chat_completion_path: '/v1/chat/completions',
    openai_response_path: '/v1/responses',
    anthropic_message_path: '/v1/messages',
    keys: [{ name: 'key-1', key: '', enabled: true }],
    models: [],
    grants: new Map(),
    custom_header: [],
    custom_header_model_only: false,
    channel_proxy: '',
    param_override: '',
    match_regex: '',
    cooldown_rules: [],
    strip_responses_history: false,
};

// fromChannel 把渠道完整配置还原为表单状态; 授权读写都按名称, 直接建索引即可。
export function fromChannel(channel: ChannelDetail): ChannelFormState {
    const allowedProtocols = normalizeAllowedProtocols(channel.allowed_protocols);
    return {
        name: channel.name,
        dialect: channel.dialect,
        base_url: channel.base_url,
        merge_v1_path: channel.merge_v1_path ?? false,
        enabled: channel.enabled,
        follow_global_auto_update: channel.follow_global_auto_update ?? true,
        max_concurrency: channel.max_concurrency ?? 0,
        allowed_protocols: allowedProtocols,
        proxy: channel.proxy,
        openai_chat_completion_path: channel.openai_chat_completion_path || emptyFormState.openai_chat_completion_path,
        openai_response_path: channel.openai_response_path || emptyFormState.openai_response_path,
        anthropic_message_path: channel.anthropic_message_path || emptyFormState.anthropic_message_path,
        keys: channel.keys.map(({ name, key, enabled }) => ({ name, key, enabled })),
        models: [...channel.models],
        grants: new Map(channel.grants.map((g) => [grantKey(g.model_name, g.key_name), g.protocols])),
        custom_header: channel.custom_header,
        custom_header_model_only: channel.custom_header_model_only ?? false,
        channel_proxy: channel.channel_proxy,
        param_override: channel.param_override,
        match_regex: channel.match_regex,
        cooldown_rules: cloneCooldownRules(channel.cooldown_rules),
        strip_responses_history: channel.strip_responses_history ?? false,
    };
}

// toChannelConfig 生成渠道自身的配置字段, 提交与探测共用。
// 探测只用得上其中的地址, 路径, 代理与过滤表达式, 但必须与保存后生效的完全一致, 故由同一处给出。
export function toChannelConfig(state: ChannelFormState) {
    return {
        name: state.name.trim(),
        dialect: state.dialect,
        enabled: state.enabled,
        follow_global_auto_update: state.follow_global_auto_update,
        max_concurrency: state.max_concurrency,
        allowed_protocols: normalizeAllowedProtocols(state.allowed_protocols),
        base_url: state.base_url.trim(),
        merge_v1_path: state.merge_v1_path,
        openai_chat_completion_path: state.openai_chat_completion_path.trim(),
        openai_response_path: state.openai_response_path.trim(),
        anthropic_message_path: state.anthropic_message_path.trim(),
        proxy: state.proxy,
        custom_header: state.custom_header.filter((h) => h.header_key.trim() && h.header_value !== ''),
        custom_header_model_only: state.custom_header_model_only,
        channel_proxy: state.channel_proxy.trim(),
        param_override: state.param_override.trim(),
        match_regex: state.match_regex.trim(),
        cooldown_rules: cloneCooldownRules(state.cooldown_rules).map((rule) => ({
            ...rule,
            error_code: rule.error_code.trim(),
            keyword: rule.keyword.trim(),
        })),
        strip_responses_history: state.strip_responses_history,
    };
}

// toChannelDetail 把表单状态还原为提交用的完整配置; 创建时 id 取 0, 由后端分配。
// 读写同构, 提交即全量: 无需与原渠道逐字段比对, 表单本就一次给出完整配置。
// 协议位为空的条目不是授权, 在此丢弃。
export function toChannelDetail(state: ChannelFormState, id: number): ChannelDetail {
    const allowedProtocols = normalizeAllowedProtocols(state.allowed_protocols);
    return {
        ...toChannelConfig(state),
        id,
        keys: state.keys.map(({ name, key, enabled }) => ({ name: name.trim(), key: key.trim(), enabled })),
        models: [...state.models],
        grants: [...state.grants]
            .map(([mapKey, protocols]) => [mapKey, protocols & allowedProtocols] as const)
            .filter(([, protocols]) => protocols !== 0)
            .map(([mapKey, protocols]) => {
                const [model_name, key_name] = mapKey.split('\0');
                return { model_name, key_name, protocols };
            }),
    };
}

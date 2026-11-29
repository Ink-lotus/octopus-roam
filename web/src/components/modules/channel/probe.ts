import { useLayoutEffect, useRef, useState, type Dispatch, type SetStateAction } from 'react';
import { toast } from 'sonner';
import { useTranslations } from 'use-intl';
import { useFetchModel } from '@/api/channel';
import { grantKey, toChannelConfig, type ChannelFormState } from './state';

export type ModelProbe = ReturnType<typeof useModelProbe>;

// useModelProbe 按凭据探测上游模型列表, 供模型页与凭据页共用。
// 两侧并发探测与协议位判定都在后端完成, 此处只负责转圈状态, 结果并入表单和结果提示。
export function useModelProbe(state: ChannelFormState, setState: Dispatch<SetStateAction<ChannelFormState>>) {
    const t = useTranslations('channel.form');
    const fetchModel = useFetchModel();
    const [pendingKey, setPendingKey] = useState<string | null>(null); // 正在探测的凭据名称, 只转动该行的图标。
    const revision = useRef(0);
    // 探测期间换了地址、协议或凭据时，丢弃旧上游的结果。
    useLayoutEffect(() => () => { revision.current++; }, [
        state.base_url, state.merge_v1_path, state.openai_chat_completion_path, state.openai_response_path,
        state.anthropic_message_path, state.allowed_protocols, state.keys, state.proxy, state.channel_proxy,
        state.custom_header, state.match_regex,
    ]);

    // probe 探测指定凭据可用的模型, 结果并入模型集合与授权表。
    // 上游未返回但本地已有的模型保留: 静默删除会打断正在使用该模型的路由。
    const probe = async (keyName: string) => {
        // 模型页的刷新按钮不按凭据禁用, 选中的凭据可能还没填 Key, 在此挡掉空请求。
        const channelKey = state.keys.find((k) => k.name === keyName);
        if (!channelKey || channelKey.key.trim() === '') return;

        const requestedRevision = revision.current;
        setPendingKey(keyName);
        try {
            // 探测用的地址, 路径, 代理和过滤表达式必须和保存后生效的完全一致, 否则这里探到的模型
            // 与实际转发时能用的模型会不一样; 故与提交共用同一份配置, 探测用不上的字段由后端忽略。
            const fetched = await fetchModel.mutateAsync({
                channel: toChannelConfig(state),
                key: channelKey.key.trim(),
            });
            if (revision.current !== requestedRevision) return;
            if (fetched.length === 0) {
                toast.warning(t('modelRefreshEmpty'));
                return;
            }
            setState((current) => {
                const models = [...current.models];
                const grants = new Map(current.grants);
                for (const { name, protocols } of fetched) {
                    if (!models.includes(name)) models.push(name);
                    const mapKey = grantKey(name, channelKey.name);
                    if (!grants.has(mapKey)) grants.set(mapKey, protocols);
                }
                return { ...current, models, grants };
            });
            toast.success(t('modelRefreshSuccess', { count: fetched.length }));
        } catch (error) {
            if (revision.current === requestedRevision) toast.error(t('modelRefreshFailed'), { description: String(error) });
        } finally {
            setPendingKey((pending) => pending === keyName ? null : pending);
        }
    };

    return { probe, pendingKey };
}

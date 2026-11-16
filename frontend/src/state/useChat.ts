import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { type Bridge, connect, errorText } from "../lib/bridge.ts";
import { type Live, applyEvent, emptyLive } from "../lib/live.ts";
import { type Conversation, type Opened, type ProviderStatus, type Settings, isReady } from "../lib/types.ts";

/**
 * All the state of the window, and the only place that calls the backend.
 * Components get values and actions from here and hold no backend call.
 */
export function useChat() {
  const [bridge, setBridge] = useState<Bridge | null>(null);
  const [providers, setProviders] = useState<ProviderStatus[]>([]);
  const [checking, setChecking] = useState(true);
  const [conversations, setConversations] = useState<Conversation[]>([]);
  const [opened, setOpened] = useState<Opened | null>(null);
  // A conversation has an entry in live while its reply streams.
  const [live, setLive] = useState<Record<string, Live>>({});
  const [error, setError] = useState("");
  const activeId = useRef<string | null>(null);

  const fail = useCallback((e: unknown) => setError(errorText(e)), []);
  const dropLive = (id: string) =>
    setLive((l) => {
      const next = { ...l };
      delete next[id];
      return next;
    });

  useEffect(() => {
    let off = () => {};
    let gone = false;
    connect().then((b) => {
      if (gone) return;
      setBridge(b);
      off = b.onChatEvent(({ conversationId: id, event }) => {
        if (event.kind !== "end") {
          setLive((l) => ({ ...l, [id]: applyEvent(l[id] ?? emptyLive(), event) }));
          return;
        }
        // The turn is saved. Load it, then drop the streamed copy in the
        // same render, so the reply does not blink.
        b.backend.Conversations().then(setConversations, fail);
        if (activeId.current !== id) return dropLive(id);
        b.backend.Open(id).then((o) => {
          if (activeId.current === id) setOpened(o);
          dropLive(id);
        }, fail);
      });
      b.backend.Providers().then(setProviders, fail).finally(() => setChecking(false));
      b.backend.Conversations().then((list) => {
        setConversations(list);
        const first = list[0];
        if (first) {
          activeId.current = first.id;
          b.backend.Open(first.id).then(setOpened, fail);
        }
      }, fail);
    }, fail);
    return () => {
      gone = true;
      off();
    };
  }, [fail]);

  const select = useCallback(
    async (id: string | null) => {
      activeId.current = id;
      if (!id || !bridge) return setOpened(null);
      try {
        const o = await bridge.backend.Open(id);
        if (activeId.current === id) setOpened(o);
      } catch (e) {
        fail(e);
      }
    },
    [bridge, fail],
  );

  const recheck = useCallback(async () => {
    if (!bridge) return;
    setChecking(true);
    try {
      setProviders(await bridge.backend.Providers());
    } catch (e) {
      fail(e);
    } finally {
      setChecking(false);
    }
  }, [bridge, fail]);

  const send = useCallback(
    async (text: string) => {
      if (!bridge) return;
      let id = activeId.current;
      try {
        if (!id) {
          // A new chat starts on the first provider that is ready.
          const provider = providers.find(isReady)?.id ?? providers[0]?.id;
          const c = await bridge.backend.Create({ provider });
          id = activeId.current = c.id;
          setOpened({ conversation: c, turns: [], running: false });
        }
        const target = id;
        // Set live before the call: the first event can beat the return.
        setLive((l) => ({ ...l, [target]: emptyLive() }));
        const turn = await bridge.backend.Send(target, text);
        setOpened((o) => (o && o.conversation.id === target ? { ...o, turns: [...o.turns, turn] } : o));
        setConversations(await bridge.backend.Conversations());
      } catch (e) {
        if (id) dropLive(id);
        fail(e);
      }
    },
    [bridge, providers, fail],
  );

  const stop = useCallback(() => {
    if (bridge && activeId.current) bridge.backend.Stop(activeId.current).catch(fail);
  }, [bridge, fail]);

  const update = useCallback(
    async (patch: Partial<Settings>) => {
      if (!bridge || !opened) return;
      const c = opened.conversation;
      const next: Settings = { title: c.title, provider: c.provider, model: c.model ?? "", mode: c.mode, workspace: c.workspace, ...patch };
      try {
        const saved = await bridge.backend.Update(c.id, next);
        setOpened((o) => (o && o.conversation.id === saved.id ? { ...o, conversation: saved } : o));
        setConversations(await bridge.backend.Conversations());
      } catch (e) {
        fail(e);
      }
    },
    [bridge, opened, fail],
  );

  const pickWorkspace = useCallback(async () => {
    if (!bridge || !opened) return;
    try {
      const dir = await bridge.backend.PickWorkspace(opened.conversation.workspace);
      if (dir) await update({ workspace: dir });
    } catch (e) {
      fail(e);
    }
  }, [bridge, opened, update, fail]);

  const remove = useCallback(
    async (id: string) => {
      if (!bridge) return;
      try {
        await bridge.backend.Delete(id);
        dropLive(id);
        if (activeId.current === id) {
          activeId.current = null;
          setOpened(null);
        }
        setConversations(await bridge.backend.Conversations());
      } catch (e) {
        fail(e);
      }
    },
    [bridge, fail],
  );

  const openDocs = useCallback((url: string) => bridge?.backend.OpenDocs(url).catch(fail), [bridge, fail]);

  const activeLive = opened ? live[opened.conversation.id] : undefined;
  const provider = useMemo(
    () => providers.find((p) => p.id === (opened?.conversation.provider ?? providers.find(isReady)?.id ?? providers[0]?.id)),
    [providers, opened],
  );

  return {
    connected: bridge !== null,
    providers,
    provider,
    checking,
    conversations,
    opened,
    live: activeLive,
    runningIds: live,
    error,
    clearError: () => setError(""),
    select,
    newChat: () => select(null),
    send,
    stop,
    update,
    pickWorkspace,
    remove,
    recheck,
    openDocs,
  };
}

export type Chat = ReturnType<typeof useChat>;

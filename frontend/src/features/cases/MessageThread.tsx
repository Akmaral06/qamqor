import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { listMessages, sendMessage } from '../../api/messages'
import { Spinner, ErrorState, EmptyState } from '../../components/ui/Feedback'
import { Button } from '../../components/ui/Button'
import { Textarea } from '../../components/ui/Field'
import { ApiRequestError } from '../../api/client'
import { useAuthStore } from '../../store/authStore'

export function MessageThread({
                                  caseId,
                                  canSend = true,
                                  lockedHint,
                              }: {
    caseId: string
    // Pass false to hide the send form entirely (e.g. a lawyer who hasn't
    // claimed this case yet) and show lockedHint instead.
    canSend?: boolean
    lockedHint?: string
}) {
    const currentUserId = useAuthStore((s) => s.user?.id)
    const role = useAuthStore((s) => s.user?.role)
    const queryClient = useQueryClient()
    const [body, setBody] = useState('')

    const { data, isLoading, isError, error, refetch } = useQuery({
        queryKey: ['messages', caseId],
        queryFn: () => listMessages(caseId),
        refetchInterval: 15000,
    })

    // The lawyer must send the first message - the client can only reply
    // once the thread already has something in it.
    const waitingForLawyer = role === 'client' && (data?.length ?? 0) === 0
    const sendAllowed = canSend && !waitingForLawyer

    const send = useMutation({
        mutationFn: () => sendMessage(caseId, body),
        onSuccess: () => {
            setBody('')
            queryClient.invalidateQueries({ queryKey: ['messages', caseId] })
        },
    })

    return (
        <div className="flex h-full flex-col gap-3">
            <div className="flex-1 space-y-2 overflow-y-auto">
                {isLoading && <Spinner label="Загружаем переписку…" />}
                {isError && <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />}
                {data && data.length === 0 && <EmptyState title="Сообщений пока нет" hint="Начните переписку по делу." />}
                {data?.map((msg) => {
                    const mine = msg.sender_id === currentUserId
                    return (
                        <div key={msg.id} className={`flex ${mine ? 'justify-end' : 'justify-start'}`}>
                            <div
                                className={`max-w-[70%] rounded-lg border px-4 py-2 text-sm ${
                                    mine ? 'border-accent-600 bg-accent-700 text-white' : 'border-slate-700 bg-ink-800 text-slate-100'
                                }`}
                            >
                                <p>{msg.body}</p>
                                <p className={`mt-1 text-[10px] ${mine ? 'text-accent-100' : 'text-slate-500'}`}>
                                    {new Date(msg.created_at).toLocaleString('ru-RU')}
                                </p>
                            </div>
                        </div>
                    )
                })}
            </div>
            {sendAllowed ? (
                <form
                    onSubmit={(e) => {
                        e.preventDefault()
                        if (body.trim()) send.mutate()
                    }}
                    className="flex gap-2"
                >
                    <Textarea
                        value={body}
                        onChange={(e) => setBody(e.target.value)}
                        rows={1}
                        placeholder="Написать сообщение…"
                        className="flex-1 resize-none"
                        onKeyDown={(e) => {
                            if (e.key === 'Enter' && !e.shiftKey) {
                                e.preventDefault()
                                if (body.trim()) send.mutate()
                            }
                        }}
                    />
                    <Button type="submit" loading={send.isPending} disabled={!body.trim()}>
                        Отправить
                    </Button>
                </form>
            ) : (
                <div className="rounded-lg border border-slate-700 bg-ink-800 px-4 py-3 text-sm text-slate-400">
                    {!canSend
                        ? (lockedHint ?? 'Сообщения станут доступны после того, как вы возьмёте дело в работу.')
                        : 'Дождитесь первого сообщения от юриста.'}
                </div>
            )}
        </div>
    )
}
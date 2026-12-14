import { useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { deleteDocument, downloadDocument, listDocuments, uploadDocument } from '../../api/documents'
import { Spinner, ErrorState, EmptyState, Card, StatusBadge } from '../../components/ui/Feedback'
import { Button } from '../../components/ui/Button'
import { ApiRequestError } from '../../api/client'

function formatSize(bytes: number) {
  if (bytes < 1024) return `${bytes} Б`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} КБ`
  return `${(bytes / 1024 / 1024).toFixed(1)} МБ`
}

export function DocumentsPanel({ caseId, canManage }: { caseId: string; canManage: boolean }) {
  const queryClient = useQueryClient()
  const fileInput = useRef<HTMLInputElement>(null)
  const [dragOver, setDragOver] = useState(false)

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['documents', caseId],
    queryFn: () => listDocuments(caseId),
  })

  const upload = useMutation({
    mutationFn: (file: File) => uploadDocument(caseId, file),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['documents', caseId] })
      queryClient.invalidateQueries({ queryKey: ['gaps', caseId] })
      queryClient.invalidateQueries({ queryKey: ['case', caseId] })
    },
  })

  const remove = useMutation({
    mutationFn: deleteDocument,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['documents', caseId] })
      queryClient.invalidateQueries({ queryKey: ['gaps', caseId] })
    },
  })

  function handleFiles(files: FileList | null) {
    if (!files || files.length === 0) return
    Array.from(files).forEach((file) => upload.mutate(file))
  }

  return (
      <div className="space-y-4">
        {canManage && (
            <div
                onDragOver={(e) => {
                  e.preventDefault()
                  setDragOver(true)
                }}
                onDragLeave={() => setDragOver(false)}
                onDrop={(e) => {
                  e.preventDefault()
                  setDragOver(false)
                  handleFiles(e.dataTransfer.files)
                }}
                onClick={() => fileInput.current?.click()}
                className={`cursor-pointer rounded-lg border-2 border-dashed px-6 py-8 text-center text-sm transition-colors ${
                    dragOver ? 'border-accent-600 bg-accent-900/20 text-accent-200' : 'border-slate-700 text-slate-400 hover:border-slate-500'
                }`}
            >
              Перетащите файлы сюда или нажмите, чтобы выбрать (PDF, DOCX, PNG, JPG — до 20 МБ)
              <input
                  ref={fileInput}
                  type="file"
                  multiple
                  className="hidden"
                  onChange={(e) => handleFiles(e.target.files)}
              />
            </div>
        )}
        {upload.isError && <ErrorState message={(upload.error as ApiRequestError).message} />}

        {isLoading && <Spinner label="Загружаем список документов…" />}
        {isError && <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />}
        {data && data.length === 0 && <EmptyState title="Документы ещё не загружены" />}

        {data && data.length > 0 && (
            <ul className="space-y-2">
              {data.map((doc) => (
                  <Card key={doc.id} className="flex items-center justify-between gap-3 px-4 py-3">
                    <div className="min-w-0">
                      <p className="truncate text-sm font-medium text-slate-100">{doc.file_name}</p>
                      <p className="text-xs text-slate-500">
                        {formatSize(doc.size_bytes)} · {new Date(doc.created_at).toLocaleString('ru-RU')}
                      </p>
                      {doc.ai_notes && <p className="mt-1 text-xs text-slate-400">{doc.ai_notes}</p>}
                    </div>
                    <div className="flex shrink-0 items-center gap-2">
                      <StatusBadge status={doc.status} />
                      <Button variant="ghost" onClick={() => downloadDocument(doc.id, doc.file_name)}>
                        Скачать
                      </Button>
                      {canManage && (
                          <Button variant="ghost" onClick={() => remove.mutate(doc.id)} className="text-red-400 hover:text-red-300">
                            Удалить
                          </Button>
                      )}
                    </div>
                  </Card>
              ))}
            </ul>
        )}
      </div>
  )
}
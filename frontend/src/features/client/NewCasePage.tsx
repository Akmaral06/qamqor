import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useMutation } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { createCase } from '../../api/cases'
import { Button } from '../../components/ui/Button'
import { Input, Textarea } from '../../components/ui/Field'
import { Card } from '../../components/ui/Feedback'
import { Reveal } from '../../components/ui/Reveal'
import { ServerError } from '../auth/LoginPage'

const schema = z.object({
  title: z.string().min(3, 'Минимум 3 символа').max(200),
  description: z.string().min(10, 'Опишите ситуацию подробнее (минимум 10 символов)'),
})
type FormValues = z.infer<typeof schema>

export function NewCasePage() {
  const navigate = useNavigate()
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<FormValues>({ resolver: zodResolver(schema) })

  const create = useMutation({
    mutationFn: createCase,
    onSuccess: (created) => navigate(`/client/${created.id}`),
  })

  return (
      <div className="mx-auto max-w-2xl space-y-6">
        <Reveal>
          <p className="text-xs font-semibold uppercase tracking-[0.2em] text-accent-500">Клиент</p>
          <h1 className="mt-2 text-2xl font-bold uppercase tracking-wide text-white">Новое обращение</h1>
          <span className="mt-3 block h-0.5 w-12 bg-accent-600" />
          <p className="mt-3 text-sm text-slate-400">
            Опишите ситуацию своими словами — ИИ задаст уточняющие вопросы и поможет собрать документы.
          </p>
        </Reveal>
        <Reveal delay={120}>
          <Card className="p-6">
            <form onSubmit={handleSubmit((v) => create.mutate(v))} className="space-y-4">
              <Input
                  label="Короткое название обращения"
                  placeholder="Например: Невыплата зарплаты и увольнение"
                  {...register('title')}
                  error={errors.title?.message}
              />
              <Textarea
                  label="Опишите, что произошло"
                  rows={8}
                  placeholder="Расскажите своими словами: что случилось, когда, кто участвовал…"
                  {...register('description')}
                  error={errors.description?.message}
              />
              {create.isError && <ServerError error={create.error} />}
              <Button type="submit" loading={create.isPending} className="w-full">
                Начать диалог с ИИ
              </Button>
            </form>
          </Card>
        </Reveal>
      </div>
  )
}
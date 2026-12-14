import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Link } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { Input } from '../../components/ui/Field'
import { Reveal } from '../../components/ui/Reveal'
import { useAuth } from '../../hooks/useAuth'
import { ApiRequestError } from '../../api/client'
import { ScaleIcon } from '../../components/ui/icons'

const schema = z.object({
  email: z.string().email('Введите корректный email'),
  password: z.string().min(1, 'Введите пароль'),
})
type FormValues = z.infer<typeof schema>

export function LoginPage() {
  const { login } = useAuth()
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<FormValues>({ resolver: zodResolver(schema) })

  const onSubmit = (values: FormValues) => login.mutate(values)

  return (
      <AuthLayout eyebrow="Личный кабинет" title="Вход">
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <Input label="Почта" type="email" placeholder="you@example.com" {...register('email')} error={errors.email?.message} />
          <Input label="Пароль" type="password" placeholder="••••••••" {...register('password')} error={errors.password?.message} />
          {login.isError && <ServerError error={login.error} />}
          <Button type="submit" className="w-full" loading={login.isPending}>
            Продолжить
          </Button>
        </form>
        <p className="mt-5 text-center text-sm text-slate-500">
          Нет кабинета?{' '}
          <Link to="/register" className="font-medium text-accent-500 hover:text-accent-400 hover:underline">
            Регистрация
          </Link>
        </p>
      </AuthLayout>
  )
}

/**
 * Single centered card, no split hero photo - matches the reference design
 * the user provided (a real law-firm client portal): a small red-dash
 * eyebrow label, a big bold uppercase heading, and one rounded dark card
 * holding the form. Used by both LoginPage and RegisterPage so the two
 * screens stay visually identical apart from their field set.
 */
export function AuthLayout({
                             eyebrow,
                             title,
                             children,
                           }: {
  eyebrow: string
  title: string
  children: React.ReactNode
}) {
  return (
      <div className="flex min-h-screen flex-col bg-ink-900">
        <header className="border-b border-slate-800/80 px-5 py-5 sm:px-8">
          <Link to="/" className="inline-flex items-center gap-2">
            <span className="h-5 w-1 bg-accent-600" />
            <span className="text-lg font-bold uppercase tracking-wide text-white">Qamqor</span>
          </Link>
        </header>

        <div className="flex flex-1 items-center justify-center px-4 py-14">
          <Reveal className="w-full max-w-md">
            <div className="flex items-center gap-2">
              <span className="h-4 w-4 bg-accent-600" />
              <p className="text-xs font-semibold uppercase tracking-[0.25em] text-slate-400">{eyebrow}</p>
            </div>
            <h1 className="mt-3 text-4xl font-bold uppercase tracking-tight text-white">{title}</h1>

            <div className="mt-8 rounded-lg border border-slate-700 bg-ink-800 p-6 sm:p-8">{children}</div>

            <p className="mt-6 flex items-center justify-center gap-2 text-xs text-slate-600">
              <ScaleIcon className="h-3.5 w-3.5" />© {new Date().getFullYear()} Qamqor — дипломный проект
            </p>
          </Reveal>
        </div>
      </div>
  )
}

export function ServerError({ error }: { error: unknown }) {
  const message = error instanceof ApiRequestError ? error.message : 'Что-то пошло не так, попробуйте ещё раз.'
  return <p className="rounded-lg border border-red-900 bg-red-950/60 px-3 py-2 text-sm text-red-200">{message}</p>
}
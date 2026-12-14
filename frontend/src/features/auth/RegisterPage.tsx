import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Link } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { Input, Select } from '../../components/ui/Field'
import { useAuth } from '../../hooks/useAuth'
import { AuthLayout, ServerError } from './LoginPage'

const schema = z.object({
  full_name: z.string().min(2, 'Введите имя и фамилию'),
  email: z.string().email('Введите корректный email'),
  password: z.string().min(8, 'Минимум 8 символов'),
  role: z.enum(['client', 'lawyer']),
  phone: z.string().optional(),
})
type FormValues = z.infer<typeof schema>

export function RegisterPage() {
  const { register: doRegister } = useAuth()
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<FormValues>({ resolver: zodResolver(schema), defaultValues: { role: 'client' } })

  const onSubmit = (values: FormValues) => doRegister.mutate(values)

  return (
      <AuthLayout eyebrow="Личный кабинет" title="Регистрация">
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <Input label="Имя и фамилия" placeholder="Данияр Клиентов" {...register('full_name')} error={errors.full_name?.message} />
          <Input label="Почта" type="email" placeholder="you@example.com" {...register('email')} error={errors.email?.message} />
          <Input label="Пароль" type="password" placeholder="Минимум 8 символов" {...register('password')} error={errors.password?.message} />
          <Input label="Телефон (необязательно)" placeholder="+7 7XX XXX XX XX" {...register('phone')} />
          <Select label="Роль" {...register('role')} error={errors.role?.message}>
            <option value="client">Клиент — ищу юридическую помощь</option>
            <option value="lawyer">Юрист — работаю с обращениями</option>
          </Select>
          {doRegister.isError && <ServerError error={doRegister.error} />}
          <Button type="submit" className="w-full" loading={doRegister.isPending}>
            Создать аккаунт
          </Button>
        </form>
        <p className="mt-5 text-center text-sm text-slate-500">
          Уже есть кабинет?{' '}
          <Link to="/login" className="font-medium text-accent-500 hover:text-accent-400 hover:underline">
            Войти
          </Link>
        </p>
      </AuthLayout>
  )
}
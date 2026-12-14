import { Link } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { Reveal } from '../../components/ui/Reveal'
import {
    ScaleIcon,
    ChatIcon,
    FolderIcon,
    DocumentIcon,
    InboxIcon,
    BookIcon,
    ShieldIcon,
    UsersIcon,
    CheckCircleIcon,
    ClockIcon,
    ArrowRightIcon,
} from '../../components/ui/icons'

/**
 * Public, unauthenticated landing/marketing page shown at "/" to anyone who
 * isn't logged in - a courtroom-style, dark "premium law firm" look (split
 * hero with a half-screen photo, uppercase headings with a short red accent
 * rule, cards with a thin top border) matching the reference the user
 * provided, built from the app's existing brand/accent/ink color tokens so
 * it reads as one visual system with the rest of Qamqor rather than a
 * bolted-on page.
 */
export function LandingPage() {
    return (
        <div className="min-h-screen bg-ink-900 text-slate-100">
            <Nav />
            <Hero />
            <TrustStrip />
            <Features />
            <HowItWorks />
            <RolesSplit />
            <ArticlesTeaser />
            <FinalCta />
            <Footer />
        </div>
    )
}

/* ---------------------------------------------------------------------- */
/* Nav                                                                     */
/* ---------------------------------------------------------------------- */

function Nav() {
    return (
        <header className="sticky top-0 z-30 border-b border-slate-800/80 bg-ink-900/90 backdrop-blur">
            <div className="mx-auto flex h-16 max-w-7xl items-center justify-between px-5 sm:px-8">
                <div className="flex items-center gap-2">
                    <span className="h-5 w-1 bg-accent-600" />
                    <span className="text-lg font-bold uppercase tracking-wide text-white">Qamqor</span>
                </div>
                <nav className="hidden items-center gap-8 text-sm font-medium uppercase tracking-wide text-slate-400 md:flex">
                    <a href="#features" className="transition-colors hover:text-white">
                        Платформа
                    </a>
                    <a href="#how" className="transition-colors hover:text-white">
                        Как это работает
                    </a>
                    <a href="#roles" className="transition-colors hover:text-white">
                        Для кого
                    </a>
                    <a href="#articles" className="transition-colors hover:text-white">
                        Статьи
                    </a>
                </nav>
                <div className="flex items-center gap-3">
                    <Link to="/login" className="hidden text-sm font-semibold uppercase tracking-wide text-slate-300 transition-colors hover:text-white sm:block">
                        Войти
                    </Link>
                    <Link to="/register">
                        <Button className="text-xs sm:text-sm">Подать обращение</Button>
                    </Link>
                </div>
            </div>
        </header>
    )
}

/* ---------------------------------------------------------------------- */
/* Hero - split screen, photo on the right half, exactly like reference    */
/* ---------------------------------------------------------------------- */

function Hero() {
    return (
        <section className="relative overflow-hidden border-b border-slate-800">
            <div className="mx-auto flex min-h-[640px] max-w-7xl flex-col lg:flex-row">
                {/* Left: copy */}
                <div className="flex flex-1 flex-col justify-center px-5 py-20 sm:px-8 lg:py-28">
                    <div className="animate-fade-in-left max-w-xl" style={{ animationDelay: '80ms' }}>
                        <p className="text-xs font-semibold uppercase tracking-[0.25em] text-accent-500">Qamqor · Диплом-проект</p>
                        <h1 className="mt-5 text-4xl font-bold uppercase leading-[1.08] tracking-tight text-white sm:text-5xl lg:text-6xl">
                            Юридическая помощь,
                            <br />
                            собранная в одном месте
                        </h1>
                        <span className="mt-6 block h-1 w-16 bg-accent-600" />
                        <p className="mt-6 max-w-md text-base leading-relaxed text-slate-400">
                            Опишите ситуацию — ИИ-ассистент задаст уточняющие вопросы, соберёт факты и подготовит дело. Юрист
                            берёт его в работу, ведёт переписку и документы до результата — всё на одном экране.
                        </p>
                        <div className="mt-10 flex flex-wrap items-center gap-4">
                            <a href="#how">
                                <Button variant="secondary">Как это работает</Button>
                            </a>
                        </div>
                    </div>
                </div>

                {/* Right: half-screen photo */}
                <div
                    className="animate-fade-in-right relative min-h-[320px] flex-1 bg-brand-900 bg-cover bg-center lg:min-h-full"
                    style={{
                        animationDelay: '200ms',
                        backgroundImage:
                            "linear-gradient(100deg, rgba(10,14,22,0.55) 0%, rgba(10,14,22,0.15) 45%, rgba(10,14,22,0.75) 100%), url('https://images.unsplash.com/photo-1521791136064-7986c2920216?fm=jpg&q=75&w=1400&auto=format&fit=crop')",
                    }}
                >
                    <div className="absolute inset-0 flex items-end p-8">
                        <div className="flex items-center gap-3 border border-white/15 bg-ink-900/70 px-4 py-3 backdrop-blur">
                            <ScaleIcon className="h-5 w-5 text-accent-500" />
                            <p className="text-xs leading-snug text-slate-200">
                                От первого обращения до закрытия дела —<br />в одной прозрачной системе.
                            </p>
                        </div>
                    </div>
                </div>
            </div>
        </section>
    )
}

/* ---------------------------------------------------------------------- */
/* Thin strip under hero - what the platform actually is, no invented      */
/* numbers/stats (this is a student project, not a live business), just a  */
/* short factual line + the three roles it supports.                      */
/* ---------------------------------------------------------------------- */

function TrustStrip() {
    const items = [
        { icon: UsersIcon, label: 'Клиент · Юрист · Администратор' },
        { icon: ChatIcon, label: 'ИИ-интервью по делу' },
        { icon: ShieldIcon, label: 'Доступ только по ролям' },
        { icon: BookIcon, label: 'База знаний по законам РК' },
    ]
    return (
        <div className="border-b border-slate-800 bg-ink-800/40">
            <div className="mx-auto grid max-w-7xl grid-cols-2 gap-6 px-5 py-6 sm:px-8 md:grid-cols-4">
                {items.map(({ icon: Icon, label }, i) => (
                    <Reveal key={label} delay={i * 80} className="flex items-center gap-3">
            <span className="flex h-9 w-9 shrink-0 items-center justify-center border border-slate-700 text-accent-500">
              <Icon className="h-4 w-4" />
            </span>
                        <span className="text-xs font-medium uppercase tracking-wide text-slate-400">{label}</span>
                    </Reveal>
                ))}
            </div>
        </div>
    )
}

/* ---------------------------------------------------------------------- */
/* Feature cards - 4-column grid, thin red top rule, exactly the card      */
/* language from the reference screenshot ("С чем к нам обращаются").      */
/* ---------------------------------------------------------------------- */

const features = [
    {
        icon: ChatIcon,
        title: 'ИИ-интервью по делу',
        text: 'Ассистент задаёт уточняющие вопросы, выявляет повторы и собирает хронологию событий ещё до того, как дело увидит юрист.',
    },
    {
        icon: FolderIcon,
        title: 'Ведение дела до результата',
        text: 'Статус обращения, история событий и все действия юриста видны клиенту в реальном времени — без звонков «как там дела».',
    },
    {
        icon: DocumentIcon,
        title: 'Контроль документов',
        text: 'Система подсказывает, какие документы ожидаются по категории дела, и отмечает пробелы, пока их легко закрыть.',
    },
    {
        icon: InboxIcon,
        title: 'Защищённая переписка',
        text: 'Клиент и юрист общаются внутри дела — сообщения привязаны к конкретному обращению, а не теряются в почте или мессенджере.',
    },
    {
        icon: BookIcon,
        title: 'База знаний',
        text: 'Статьи по трудовому, семейному, жилищному и другим направлениям права — с прямой ссылкой на статью закона РК.',
    },
    {
        icon: UsersIcon,
        title: 'Три роли, один процесс',
        text: 'Клиент подаёт обращение, юрист ведёт дело, администратор следит за нагрузкой и доступом — у каждого свой кабинет.',
    },
    {
        icon: ShieldIcon,
        title: 'Доступ по согласию',
        text: 'Юрист получает доступ к делу только после явного согласия клиента — действие фиксируется в журнале аудита.',
    },
    {
        icon: CheckCircleIcon,
        title: 'Прозрачные сроки',
        text: 'Каждое событие по делу — с датой и источником (клиент, юрист или ИИ), чтобы ничего не терялось в переписке.',
    },
]

function Features() {
    return (
        <section id="features" className="border-b border-slate-800 py-24">
            <div className="mx-auto max-w-7xl px-5 sm:px-8">
                <Reveal>
                    <p className="text-xs font-semibold uppercase tracking-[0.25em] text-accent-500">Платформа</p>
                    <h2 className="mt-3 text-3xl font-bold uppercase tracking-tight text-white sm:text-4xl">
                        Что умеет Qamqor
                    </h2>
                    <span className="mt-4 block h-1 w-16 bg-accent-600" />
                </Reveal>

                <div className="mt-14 grid grid-cols-1 gap-px overflow-hidden border border-slate-800 bg-slate-800 sm:grid-cols-2 lg:grid-cols-4">
                    {features.map(({ icon: Icon, title, text }, i) => (
                        <Reveal key={title} delay={(i % 4) * 90} className="group bg-ink-900 p-7 transition-colors duration-300 hover:bg-ink-800">
                            <span className="block h-0.5 w-8 bg-accent-600 transition-all duration-300 group-hover:w-14" />
                            <span className="mt-5 flex h-10 w-10 items-center justify-center border border-slate-700 text-accent-500 transition-colors duration-300 group-hover:border-accent-600">
                <Icon className="h-5 w-5" />
              </span>
                            <h3 className="mt-5 text-sm font-bold uppercase tracking-wide text-white">{title}</h3>
                            <p className="mt-3 text-sm leading-relaxed text-slate-400">{text}</p>
                        </Reveal>
                    ))}
                </div>
            </div>
        </section>
    )
}

/* ---------------------------------------------------------------------- */
/* How it works - numbered steps                                          */
/* ---------------------------------------------------------------------- */

const steps = [
    {
        n: '01',
        icon: ChatIcon,
        title: 'Опишите ситуацию',
        text: 'Расскажите, что случилось, в чате с ИИ-ассистентом — своими словами, без юридических формулировок.',
    },
    {
        n: '02',
        icon: ClockIcon,
        title: 'ИИ соберёт детали',
        text: 'Ассистент уточнит даты, стороны и документы, определит категорию дела и зафиксирует хронологию.',
    },
    {
        n: '03',
        icon: UsersIcon,
        title: 'Юрист берёт дело',
        text: 'После вашего согласия юрист получает доступ к делу и ведёт его — с полной историей и документами под рукой.',
    },
    {
        n: '04',
        icon: CheckCircleIcon,
        title: 'Результат и документы',
        text: 'Вы видите статус, переписку и шаги по делу на одном экране — от первого обращения до решения.',
    },
]

function HowItWorks() {
    return (
        <section id="how" className="border-b border-slate-800 bg-ink-800/30 py-24">
            <div className="mx-auto max-w-7xl px-5 sm:px-8">
                <Reveal>
                    <p className="text-xs font-semibold uppercase tracking-[0.25em] text-accent-500">Процесс</p>
                    <h2 className="mt-3 text-3xl font-bold uppercase tracking-tight text-white sm:text-4xl">
                        Как это работает
                    </h2>
                    <span className="mt-4 block h-1 w-16 bg-accent-600" />
                </Reveal>

                <div className="mt-14 grid grid-cols-1 gap-8 sm:grid-cols-2 lg:grid-cols-4">
                    {steps.map(({ n, icon: Icon, title, text }, i) => (
                        <Reveal key={n} delay={i * 110} className="relative border-l-2 border-slate-800 pl-6 transition-colors duration-300 hover:border-accent-600">
                            <span className="text-4xl font-bold text-slate-700">{n}</span>
                            <span className="mt-3 flex h-9 w-9 items-center justify-center border border-slate-700 text-accent-500">
                <Icon className="h-4 w-4" />
              </span>
                            <h3 className="mt-4 text-sm font-bold uppercase tracking-wide text-white">{title}</h3>
                            <p className="mt-2 text-sm leading-relaxed text-slate-400">{text}</p>
                        </Reveal>
                    ))}
                </div>
            </div>
        </section>
    )
}

/* ---------------------------------------------------------------------- */
/* Roles - split section with a second half-screen photo                  */
/* ---------------------------------------------------------------------- */

const roles = [
    { title: 'Клиент', text: 'Подаёт обращение, проходит ИИ-интервью, следит за статусом и общается с юристом.' },
    { title: 'Юрист', text: 'Видит очередь дел, работает с хронологией и документами, ведёт переписку с клиентом.' },
    { title: 'Администратор', text: 'Управляет пользователями, следит за нагрузкой и ведёт базу знаний платформы.' },
]

function RolesSplit() {
    return (
        <section id="roles" className="border-b border-slate-800">
            <div className="mx-auto flex max-w-7xl flex-col lg:flex-row">
                <div
                    className="min-h-[280px] flex-1 bg-brand-900 bg-cover bg-center lg:min-h-[520px]"
                    style={{
                        backgroundImage:
                            "linear-gradient(rgba(10,14,22,0.6), rgba(10,14,22,0.6)), url('https://images.unsplash.com/photo-1589391886645-d51941baf7fb?fm=jpg&q=75&w=1200&auto=format&fit=crop')",
                    }}
                />
                <div className="flex-1 px-5 py-20 sm:px-8 lg:py-28">
                    <Reveal>
                        <p className="text-xs font-semibold uppercase tracking-[0.25em] text-accent-500">Для кого</p>
                        <h2 className="mt-3 text-3xl font-bold uppercase tracking-tight text-white sm:text-4xl">
                            Один процесс, три роли
                        </h2>
                        <span className="mt-4 block h-1 w-16 bg-accent-600" />
                    </Reveal>
                    <ul className="mt-10 space-y-8">
                        {roles.map(({ title, text }, i) => (
                            <Reveal key={title} as="li" delay={i * 120} className="flex gap-4 border-t border-slate-800 pt-6 first:border-0 first:pt-0">
                                <span className="mt-1 text-2xl font-bold text-slate-700">{String(i + 1).padStart(2, '0')}</span>
                                <div>
                                    <h3 className="text-sm font-bold uppercase tracking-wide text-white">{title}</h3>
                                    <p className="mt-2 text-sm leading-relaxed text-slate-400">{text}</p>
                                </div>
                            </Reveal>
                        ))}
                    </ul>
                </div>
            </div>
        </section>
    )
}

/* ---------------------------------------------------------------------- */
/* Articles teaser                                                        */
/* ---------------------------------------------------------------------- */

function ArticlesTeaser() {
    return (
        <section id="articles" className="border-b border-slate-800 py-24">
            <div className="mx-auto max-w-7xl px-5 sm:px-8">
                <Reveal className="flex flex-col items-start justify-between gap-6 border border-slate-800 bg-ink-800/40 p-10 sm:flex-row sm:items-center">
                    <div>
                        <p className="text-xs font-semibold uppercase tracking-[0.25em] text-accent-500">База знаний</p>
                        <h2 className="mt-3 max-w-xl text-2xl font-bold uppercase tracking-tight text-white sm:text-3xl">
                            Статьи о законах РК, доступные без обращения
                        </h2>
                        <p className="mt-3 max-w-xl text-sm leading-relaxed text-slate-400">
                            Трудовое, семейное, жилищное, наследственное право и другие категории — каждая статья со ссылкой на
                            конкретный закон и номер статьи.
                        </p>
                    </div>
                    <Link to="/register" className="shrink-0">
                        <Button variant="secondary" className="gap-2">
                            Смотреть статьи
                            <ArrowRightIcon className="h-4 w-4" />
                        </Button>
                    </Link>
                </Reveal>
            </div>
        </section>
    )
}

/* ---------------------------------------------------------------------- */
/* Final CTA                                                              */
/* ---------------------------------------------------------------------- */

function FinalCta() {
    return (
        <section className="relative overflow-hidden border-b border-slate-800 bg-brand-900">
            <div
                className="absolute inset-0 bg-cover bg-center opacity-25"
                style={{
                    backgroundImage:
                        "url('https://images.unsplash.com/photo-1505664194779-8beaceb93744?fm=jpg&q=75&w=1600&auto=format&fit=crop')",
                }}
            />
            <div className="relative mx-auto max-w-4xl px-5 py-24 text-center sm:px-8">
                <Reveal>
                    <h2 className="text-3xl font-bold uppercase tracking-tight text-white sm:text-4xl">
                        Готовы подать первое обращение?
                    </h2>
                    <p className="mx-auto mt-4 max-w-xl text-sm leading-relaxed text-brand-100">
                        Регистрация занимает меньше минуты. Дальше с вами уже работает ИИ-ассистент.
                    </p>
                    <div className="mt-8 flex flex-wrap items-center justify-center gap-4">
                        <Link to="/register">
                            <Button className="gap-2">
                                Зарегистрироваться
                                <ArrowRightIcon className="h-4 w-4" />
                            </Button>
                        </Link>
                        <Link to="/login">
                            <Button variant="secondary">У меня уже есть аккаунт</Button>
                        </Link>
                    </div>
                </Reveal>
            </div>
        </section>
    )
}

/* ---------------------------------------------------------------------- */
/* Footer                                                                  */
/* ---------------------------------------------------------------------- */

function Footer() {
    return (
        <footer className="py-10">
            <div className="mx-auto flex max-w-7xl flex-col items-center justify-between gap-4 px-5 text-xs text-slate-500 sm:flex-row sm:px-8">
                <div className="flex items-center gap-2">
                    <span className="h-4 w-1 bg-accent-600" />
                    <span className="font-bold uppercase tracking-wide text-slate-300">Qamqor</span>
                </div>
                <p>© {new Date().getFullYear()} Qamqor — дипломный проект</p>
            </div>
        </footer>
    )
}
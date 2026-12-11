const COLLAGE_CARDS = [
    {
        title: 'Azure Suite',
        stars: 4,
        img: 'https://images.unsplash.com/photo-1618773928121-c32242e63f39?auto=format&fit=crop&w=700&q=80',
        pos: 'top-0 left-2 z-10 w-[56%]',
    },
    {
        title: 'Palm Cove Resort',
        stars: 5,
        img: 'https://images.unsplash.com/photo-1582719508461-905c673771fd?auto=format&fit=crop&w=700&q=80',
        pos: 'top-20 right-0 z-20 w-[60%]',
    },
    {
        title: 'Horizon Loft',
        stars: 5,
        img: 'https://images.unsplash.com/photo-1590490360182-c33d57733427?auto=format&fit=crop&w=700&q=80',
        pos: 'bottom-0 left-8 z-30 w-[56%]',
    },
];

export function HotelCollage() {
    return (
        <div className="relative mx-auto h-[400px] w-full max-w-[460px] sm:h-[430px] lg:col-span-5">
            {COLLAGE_CARDS.map((card) => (
                <div
                    key={card.title}
                    className={`absolute overflow-hidden rounded-2xl border-4 border-white bg-white shadow-xl shadow-slate-900/15 transition duration-300 hover:z-40 hover:-translate-y-1 ${card.pos}`}
                >
                    <img src={card.img} alt={card.title} className="h-36 w-full object-cover sm:h-40" />
                    <div className="flex items-center justify-between px-3 py-2 text-xs">
                        <span className="font-semibold text-slate-700">{card.title}</span>
                        <span className="tracking-tight text-amber-400">{'★'.repeat(card.stars)}</span>
                    </div>
                </div>
            ))}
        </div>
    );
}

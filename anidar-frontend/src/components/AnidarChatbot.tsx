import React, { useEffect, useRef, useState } from 'react';
import { MessageCircle, X, Send, Sparkles, ExternalLink, Loader2 } from 'lucide-react';
import { api } from '../lib/api';
import { pickLocale, useLangStore, type AppLocale } from '../store/langStore';

const WHATSAPP_NUMBER = '6282292301999';

interface ChatMessage {
  id: string;
  sender: 'bot' | 'user';
  text: string;
  whatsappUrl?: string;
}

interface KnowledgeEntry {
  id: string;
  keywords: string[];
  answer: Record<AppLocale, string>;
}

const KNOWLEDGE_BASE: KnowledgeEntry[] = [
  {
    id: 'dp_payment',
    keywords: [
      'dp',
      'dp umroh',
      'dp umrah',
      'berapa dp',
      '1.000.000',
      '1000000',
      '1 juta',
      '5-pos',
      '5 pos',
      'zero-deficit',
      'zero deficit',
      'bayar',
      'pembayaran',
      'payment',
      'عربون',
      'دفع',
    ],
    answer: {
      id: 'DP Umroh Anidar sebesar Rp 1.000.000 dikelola otomatis oleh mesin 5-Pos Zero-Deficit: Pos 1 Tabungan Umroh Jamaah (Rp 100.000), Pos 2 Merchandise Starter Kit, Pos 3 Cadangan Reward Pool, Pos 4 Alokasi Ujroh Keagenan, dan Pos 5 Operasional Syariah.',
      en: 'Anidar Umrah DP is Rp 1,000,000, automatically allocated by our 5-Pos Zero-Deficit engine: Pos 1 Pilgrim Umrah Savings (Rp 100,000), Pos 2 Starter Kit Merchandise, Pos 3 Reward Pool Reserve, Pos 4 Agency Ujroh Allocation, and Pos 5 Shariah Operations.',
      ar: 'يبلغ عربون العمرة في أنيدار 1,000,000 روبية، ويتم توزيعه تلقائياً عبر محرك البنود الخمسة الخالي من العجز: البند 1 مدخرات المعتمر (100,000 روبية)، البند 2 حقيبة المستلزمات، البند 3 احتياطي المكافآت، البند 4 مخصصات أجرة الشركاء، والبند 5 التشغيل الشرعي.',
    },
  },
  {
    id: 'packages',
    keywords: [
      'paket',
      'package',
      'paket umroh',
      'paket haji',
      'umroh reguler',
      'reguler',
      'vip',
      'ramadhan',
      'ramadan',
      'turki',
      'turkey',
      'keagenan',
      'furoda',
      'haji plus',
      'harga',
      'biaya',
      'price',
      'باقة',
      'باقات',
      'رمضان',
      'تركيا',
    ],
    answer: {
      id: 'Anidar Travel menyediakan paket Umroh Reguler, Umroh VIP Ramadhan, Umroh Plus Turki, Paket DP Keagenan, serta layanan Haji (Haji Plus & Furoda) dengan bimbingan manasik dan transparansi akad syariah.',
      en: 'Anidar Travel offers Regular Umrah, VIP Ramadhan Umrah, Umrah Plus Turkey, Agency DP Packages, and Hajj services (Hajj Plus & Furoda) with full manasik guidance and transparent Shariah contracts.',
      ar: 'توفر أنيدار ترافل باقات العمرة العادية، عمرة رمضان VIP، العمرة مع تركيا، باقة عربون الوكالة، وخدمات الحج (الحج السريع والفرادة) مع إرشاد المناسك وعقود شرعية شفافة.',
    },
  },
  {
    id: 'ujroh',
    keywords: [
      'ujroh',
      'komisi',
      'cair',
      'pencairan',
      'tarik',
      'withdraw',
      'disbursement',
      'bsi',
      '6.500',
      '6500',
      'kabah',
      "ka'bah",
      'golden',
      'badge',
      'سحب',
      'أجرة',
      'عمولة',
      'الكعبة',
    ],
    answer: {
      id: "Pencairan Ujroh tersedia 24/7 bagi Mitra yang telah membuka kunci Golden Ka'bah Badge. Biaya admin transfer ke Bank BSI adalah Rp 0 (Gratis), sedangkan ke bank Non-BSI dikenakan biaya Rp 6.500.",
      en: "Ujroh disbursement is available 24/7 for Partners with an unlocked Golden Ka'bah Badge. Transfer fee to BSI Bank is Rp 0 (Free), while Non-BSI banks incur a Rp 6,500 admin fee.",
      ar: 'يتوفر سحب الأجرة على مدار الساعة (24/7) للشركاء الحاصلين على شارة الكعبة الذهبية. رسوم التحويل لبنك BSI هي 0 روبية (مجاناً)، وللبنوك الأخرى 6,500 روبية.',
    },
  },
  {
    id: 'passport',
    keywords: [
      'paspor',
      'passport',
      'ocr',
      'scan',
      'masa berlaku',
      '6 bulan',
      '6 months',
      'جواز',
      'مسح',
    ],
    answer: {
      id: 'Syarat paspor jamaah Haji & Umroh wajib memiliki masa berlaku minimal 6 bulan sebelum tanggal keberangkatan. Anda dapat menggunakan fitur AI OCR Paspor di portal untuk memindai dan memvalidasi masa berlaku paspor secara instan.',
      en: 'Pilgrim passports for Hajj & Umrah must be valid for at least 6 months prior to departure. You can use the AI Passport OCR feature in the portal to scan and validate passport expiry instantly.',
      ar: 'يجب أن يكون جواز سفر المعتمر أو الحاج سارياً لمدة لا تقل عن 6 أشهر قبل تاريخ السفر. يمكنك استخدام ميزة مسح الجواز بالذكاء الاصطناعي في البوابة للتحقق الفوري.',
    },
  },
  {
    id: 'voice_doa',
    keywords: [
      'doa',
      'dua',
      'voice',
      'suara',
      'audio',
      'manasik',
      'talbiyah',
      'tawaf',
      'sai',
      'دعاء',
      'أدعية',
      'صوت',
    ],
    answer: {
      id: "Fitur Voice Doa Ka'bah menyediakan panduan audio doa Tawaf, Sa'i, Ihram, dan doa harian ibadah Umroh & Haji yang dapat diakses secara offline saat berada di Tanah Suci.",
      en: "The Ka'bah Voice Dua feature provides offline-ready audio prayer guides for Tawaf, Sa'i, Ihram, and daily Umrah & Hajj rituals while in the Holy Land.",
      ar: 'توفر ميزة أدعية الكعبة الصوتية أدلة صوتية لأدعية الطواف والسعي والإحرام والأدعية اليومية للعمرة والحج، وتعمل دون إنترنت أثناء وجودك في الأراضي المقدسة.',
    },
  },
  {
    id: 'registration',
    keywords: [
      'daftar',
      'registrasi',
      'register',
      'mitra',
      'jamaah',
      'agen',
      'partner',
      'nik',
      'referral',
      'تسجيل',
      'شريك',
      'معتمر',
    ],
    answer: {
      id: 'Pendaftaran Mitra & Jamaah dapat dilakukan di halaman Registrasi dengan menyiapkan Nama Lengkap (sesuai KTP), Email, Nomor WhatsApp, NIK 16 digit, rekening bank pencairan (BSI bebas biaya), dan Kode Referral sponsor (opsional).',
      en: 'Partner & Pilgrim registration can be completed on the Register page using your Full Name (as on ID), Email, WhatsApp number, 16-digit NIK, disbursement bank account (BSI is fee-free), and optional sponsor referral code.',
      ar: 'يمكن تسجيل الشركاء والمعتمرين عبر صفحة التسجيل باستخدام الاسم الكامل، البريد الإلكتروني، رقم واتساب، رقم الهوية (16 رقماً)، الحساب البنكي للصرف (BSI بدون رسوم)، ورمز الإحالة الاختياري.',
    },
  },
  {
    id: 'profile',
    keywords: [
      'anidar',
      'profil',
      'profile',
      'travel',
      'syariah',
      'shariah',
      'tentang',
      'about',
      'siapa',
      'who',
      'أنيدار',
      'نبذة',
      'شركة',
    ],
    answer: {
      id: 'Anidar Travel adalah ekosistem pintar keagenan Haji & Umroh Syariah dengan sistem pembayaran hybrid, pembagian 5-Pos Zero-Deficit, pencairan ujroh 24/7, AI OCR Paspor, dan Voice Doa Ka’bah.',
      en: "Anidar Travel is a smart Shariah Hajj & Umrah agency ecosystem featuring hybrid payments, 5-Pos Zero-Deficit allocation, 24/7 Ujroh disbursement, AI Passport OCR, and Ka'bah Voice Dua.",
      ar: 'أنيدار ترافل هي منظومة ذكية لوكالات الحج والعمرة الشرعية، تضم الدفع الهجين، ونظام البنود الخمسة الخالي من العجز، وصرف الأجرة 24/7، ومسح الجواز بالذكاء الاصطناعي، وأدعية الكعبة الصوتية.',
    },
  },
];

const QUICK_CHIPS: Record<AppLocale, string[]> = {
  id: ['Paket Umroh & Haji', 'Cara Bayar DP', 'Pencairan Ujroh', 'Syarat Paspor'],
  en: ['Umrah & Hajj Packages', 'How to Pay DP', 'Ujroh Withdrawal', 'Passport Rules'],
  ar: ['باقات العمرة والحج', 'طريقة دفع العربون', 'سحب الأجرة', 'شروط الجواز'],
};

function findBestMatch(query: string): KnowledgeEntry | null {
  const normalized = query.toLowerCase().trim();
  if (!normalized) return null;

  let bestEntry: KnowledgeEntry | null = null;
  let bestScore = 0;

  for (const entry of KNOWLEDGE_BASE) {
    let score = 0;
    for (const kw of entry.keywords) {
      if (normalized.includes(kw.toLowerCase())) {
        score += kw.length;
      }
    }
    if (score > bestScore) {
      bestScore = score;
      bestEntry = entry;
    }
  }

  return bestScore > 0 ? bestEntry : null;
}

function buildWhatsAppUrl(question: string, locale: AppLocale): string {
  const prefix = pickLocale(
    locale,
    'Assalamualaikum Admin Anidar Travel, saya ingin bertanya: ',
    'Assalamualaikum Anidar Travel Admin, I would like to ask: ',
    'السلام عليكم إدارة أنيدار ترافل، أود الاستفسار عن: '
  );
  return `https://wa.me/${WHATSAPP_NUMBER}?text=${encodeURIComponent(prefix + question)}`;
}

export const AnidarChatbot: React.FC = () => {
  const { locale } = useLangStore();
  const [isOpen, setIsOpen] = useState(false);
  const [input, setInput] = useState('');
  const [isSending, setIsSending] = useState(false);
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const listEndRef = useRef<HTMLDivElement | null>(null);

  const greetingText = pickLocale(
    locale,
    'Assalamualaikum! Saya Asisten Anidar Haji & Umroh. Silakan tanya seputar paket Umroh/Haji, DP Rp 1.000.000, Ujroh, paspor, atau Voice Doa.',
    'Assalamualaikum! I am the Anidar Hajj & Umrah Assistant. Ask me about Umrah/Hajj packages, Rp 1,000,000 DP, Ujroh, passport rules, or Voice Dua.',
    'السلام عليكم! أنا مساعد أنيدار للحج والعمرة. اسألني عن باقات العمرة والحج، العربون، الأجرة، شروط الجواز، أو الأدعية الصوتية.'
  );

  useEffect(() => {
    if (isOpen && messages.length === 0) {
      setMessages([{ id: 'welcome', sender: 'bot', text: greetingText }]);
    }
  }, [isOpen, messages.length, greetingText]);

  useEffect(() => {
    if (typeof listEndRef.current?.scrollIntoView === 'function') {
      listEndRef.current.scrollIntoView({ behavior: 'smooth' });
    }
  }, [messages, isOpen]);

  const handleSend = async (rawText?: string) => {
    const query = (rawText ?? input).trim();
    if (!query || isSending) return;

    const userMsg: ChatMessage = {
      id: `user-${Date.now()}`,
      sender: 'user',
      text: query,
    };

    setMessages((prev) => [...prev, userMsg]);
    if (!rawText) {
      setInput('');
    }
    setIsSending(true);

    let botMsg: ChatMessage | null = null;
    try {
      const res = await api.post<{
        data?: { reply?: string; redirect_whatsapp?: boolean; whatsapp_url?: string };
      }>('/public/chat', { message: query, locale });
      const data = res.data?.data;
      if (data?.reply) {
        botMsg = {
          id: `bot-${Date.now() + 1}`,
          sender: 'bot',
          text: data.reply,
          whatsappUrl: data.redirect_whatsapp
            ? data.whatsapp_url || buildWhatsAppUrl(query, locale)
            : undefined,
        };
      }
    } catch {
      // Fall back to local Anidar Hajj & Umrah knowledge base
    } finally {
      setIsSending(false);
    }

    if (!botMsg) {
      const match = findBestMatch(query);
      botMsg = match
        ? {
            id: `bot-${Date.now() + 1}`,
            sender: 'bot',
            text: match.answer[locale],
          }
        : {
            id: `bot-${Date.now() + 1}`,
            sender: 'bot',
            text: pickLocale(
              locale,
              'Pertanyaan Anda berada di luar topik utama panduan Anidar Haji & Umroh. Silakan lanjutkan pertanyaan ini langsung ke Customer Care / Admin Anidar melalui WhatsApp.',
              'Your question is outside our automated Anidar Hajj & Umrah guide. Please continue directly with Anidar Customer Care / Admin via WhatsApp.',
              'سؤالك خارج نطاق الدليل الآلي لأنيدار للحج والعمرة. يرجى المتابعة مباشرة مع خدمة العملاء / الإدارة عبر واتساب.'
            ),
            whatsappUrl: buildWhatsAppUrl(query, locale),
          };
    }

    setMessages((prev) => [...prev, botMsg!]);
  };

  const titleText = pickLocale(
    locale,
    'Asisten Anidar Haji & Umroh',
    'Anidar Hajj & Umrah Assistant',
    'مساعد أنيدار للحج والعمرة'
  );

  return (
    <div className="fixed bottom-20 end-4 z-50 lg:bottom-5 lg:end-5">
      {isOpen && (
        <div
          role="dialog"
          aria-label={titleText}
          className="mb-3 flex h-[470px] w-[340px] max-w-[calc(100vw-2rem)] flex-col overflow-hidden rounded-3xl border border-[#E4DEC9] bg-[#FBF9F4] shadow-2xl sm:w-[370px]"
        >
          {/* Header */}
          <div className="flex items-center justify-between gap-2 bg-[#2A261E] px-4 py-3.5 text-[#FBF9F4]">
            <div className="flex items-center gap-2.5 min-w-0">
              <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-[#FDE896] text-[#2A261E]">
                <Sparkles className="h-4 w-4" />
              </div>
              <div className="min-w-0">
                <h2 className="truncate text-xs font-extrabold text-[#FDE896]">
                  {titleText}
                </h2>
                <p className="truncate text-[10px] text-[#E4DEC9]">
                  {pickLocale(
                    locale,
                    'Online • Panduan Syariah & Layanan',
                    'Online • Shariah Guide & Support',
                    'متصل • الدليل الشرعي والدعم'
                  )}
                </p>
              </div>
            </div>

            <button
              type="button"
              onClick={() => setIsOpen(false)}
              aria-label={pickLocale(locale, 'Tutup Asisten', 'Close Assistant', 'إغلاق المساعد')}
              className="rounded-full p-1.5 text-[#E4DEC9] hover:bg-white/10 hover:text-white"
            >
              <X className="h-4 w-4" />
            </button>
          </div>

          {/* Messages */}
          <div className="flex-1 space-y-3 overflow-y-auto p-3.5 text-xs">
            {messages.map((msg) => (
              <div
                key={msg.id}
                className={`flex flex-col ${msg.sender === 'user' ? 'items-end' : 'items-start'}`}
              >
                <div
                  className={`max-w-[85%] rounded-2xl px-3.5 py-2.5 leading-relaxed ${
                    msg.sender === 'user'
                      ? 'bg-[#2A261E] text-[#FDE896]'
                      : 'border border-[#E4DEC9] bg-white text-[#2A261E]'
                  }`}
                >
                  <p className="whitespace-pre-line">{msg.text}</p>
                  {msg.whatsappUrl && (
                    <a
                      href={msg.whatsappUrl}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="mt-2.5 inline-flex items-center gap-1.5 rounded-xl bg-[#0F6B46] px-3 py-2 text-[11px] font-bold text-white shadow-xs transition hover:bg-[#0c5739]"
                    >
                      <span>
                        {pickLocale(
                          locale,
                          'Lanjut ke WhatsApp',
                          'Continue to WhatsApp',
                          'المتابعة عبر واتساب'
                        )}
                      </span>
                      <ExternalLink className="h-3.5 w-3.5" />
                    </a>
                  )}
                </div>
              </div>
            ))}
            {isSending && (
              <div
                data-testid="chatbot-loading-indicator"
                className="flex flex-col items-start"
              >
                <div className="inline-flex items-center gap-2 rounded-2xl border border-[#E4DEC9] bg-white px-3.5 py-2.5 text-[#6F685A]">
                  <span className="flex items-center gap-1" aria-hidden="true">
                    <span className="h-1.5 w-1.5 animate-bounce rounded-full bg-[#D9A404] [animation-delay:-0.3s]" />
                    <span className="h-1.5 w-1.5 animate-bounce rounded-full bg-[#D9A404] [animation-delay:-0.15s]" />
                    <span className="h-1.5 w-1.5 animate-bounce rounded-full bg-[#D9A404]" />
                  </span>
                  <span className="text-[11px] font-medium">
                    {pickLocale(
                      locale,
                      'Mencari jawaban...',
                      'Searching answer...',
                      'جاري البحث عن الإجابة...'
                    )}
                  </span>
                </div>
              </div>
            )}
            <div ref={listEndRef} />
          </div>

          {/* Quick-reply chips */}
          <div className="flex flex-wrap gap-1.5 border-t border-[#E4DEC9]/70 bg-[#EFECE3]/60 px-3 py-2">
            {QUICK_CHIPS[locale].map((chip) => (
              <button
                key={chip}
                type="button"
                onClick={() => handleSend(chip)}
                className="rounded-full border border-[#E4DEC9] bg-white px-2.5 py-1 text-[10px] font-bold text-[#5A5346] transition hover:border-[#D9A404] hover:text-[#2A261E]"
              >
                {chip}
              </button>
            ))}
          </div>

          {/* Input */}
          <form
            onSubmit={(e) => {
              e.preventDefault();
              handleSend();
            }}
            className="flex items-center gap-2 border-t border-[#E4DEC9] bg-white px-3 py-2.5"
          >
            <input
              type="text"
              value={input}
              onChange={(e) => setInput(e.target.value)}
              placeholder={pickLocale(
                locale,
                'Tulis pertanyaan Haji / Umroh...',
                'Ask about Hajj / Umrah...',
                'اكتب سؤالك عن الحج أو العمرة...'
              )}
              className="flex-1 rounded-full border border-[#E4DEC9] bg-[#FBF9F4] px-3.5 py-2 text-xs text-[#2A261E] placeholder-[#6F685A] focus:border-[#D9A404] focus:outline-none"
            />
            <button
              type="submit"
              disabled={isSending}
              aria-label={pickLocale(locale, 'Kirim pesan', 'Send message', 'إرسال الرسالة')}
              className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-[#2A261E] text-[#FDE896] transition hover:opacity-90 disabled:opacity-60"
            >
              {isSending ? (
                <Loader2 className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Send className="h-3.5 w-3.5 rtl:rotate-180" />
              )}
            </button>
          </form>
        </div>
      )}

      {/* Floating Toggle Button */}
      <button
        type="button"
        onClick={() => setIsOpen((prev) => !prev)}
        aria-label={titleText}
        className="flex items-center gap-2 rounded-full border border-[#FDE896]/50 bg-[#2A261E] px-4 py-3 text-xs font-extrabold text-[#FDE896] shadow-xl transition-transform hover:scale-105"
      >
        <MessageCircle className="h-4.5 w-4.5" />
        <span className="hidden sm:inline">{titleText}</span>
      </button>
    </div>
  );
};

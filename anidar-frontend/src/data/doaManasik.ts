export interface DoaManasikItem {
  id: string;
  stepNumber: number;
  title: string;
  category: 'Ihram & Talbiyah' | 'Masjidil Haram' | 'Thawaf' | 'Zamzam' | 'Sa\'i' | 'Tahallul';
  arabic: string;
  latin: string;
  translation: string;
  audioUrl: string;
  durationLabel: string;
  ustadzName: string;
  manasikNote: string;
}

export const DOA_MANASIK_LIST: DoaManasikItem[] = [
  {
    id: 'niat-talbiyah',
    stepNumber: 1,
    title: 'Niat Umroh & Bacaan Talbiyah',
    category: 'Ihram & Talbiyah',
    arabic:
      'لَبَّيْكَ اللَّهُمَّ عُمْرَةً ۞ لَبَّيْكَ اللَّهُمَّ لَبَّيْكَ، لَبَّيْكَ لَا شَرِيكَ لَكَ لَبَّيْكَ، إِنَّ الْحَمْدَ وَالنِّعْمَةَ لَكَ وَالْمُلْكَ، لَا شَرِيكَ لَكَ',
    latin:
      "Labbaikallaahumma 'umratan. Labbaikallaahumma labbaik, labbaika laa syariika laka labbaik, innal hamda wan-ni'mata laka wal-mulk, laa syariika lak.",
    translation:
      'Aku sambut panggilan-Mu ya Allah untuk berumroh. Aku penuhi panggilan-Mu ya Allah, aku penuhi panggilan-Mu. Tiada sekutu bagi-Mu, aku penuhi panggilan-Mu. Sesungguhnya segala puji, nikmat, dan kerajaan adalah milik-Mu, tiada sekutu bagi-Mu.',
    audioUrl: '/audio/talbiyah.mp3',
    durationLabel: '00:12',
    ustadzName: 'Ustadz Pembimbing Anidar Travel',
    manasikNote:
      'Dibaca sejak berniat ihram di Miqat hingga tiba di Masjidil Haram dan memulai Thawaf.',
  },
  {
    id: 'masjidil-haram',
    stepNumber: 2,
    title: "Doa Masuk Masjidil Haram & Melihat Ka'bah",
    category: 'Masjidil Haram',
    arabic:
      'اَللَّهُمَّ افْتَحْ لِي أَبْوَابَ رَحْمَتِكَ ۞ اَللَّهُمَّ زِدْ هَذَا الْبَيْتَ تَشْرِيفًا وَتَعْظِيمًا وَتَكْرِيمًا وَمَهَابَةً',
    latin:
      'Allaahummaftah lii abwaaba rahmatik. Allaahumma zid haadzal baita tasyriifan wa ta‘zhiiman wa takriiman wa mahaabah.',
    translation:
      'Ya Allah, bukakanlah untukku pintu-pintu rahmat-Mu. Ya Allah, tambahkanlah kemuliaan, keagungan, kehormatan, dan kewibawaan pada Baitullah ini.',
    audioUrl: '/audio/masjidil-haram.mp3',
    durationLabel: '00:09',
    ustadzName: 'Ustadz Pembimbing Anidar Travel',
    manasikNote:
      "Masuk dengan kaki kanan sambil membaca doa masuk masjid, lalu mengangkat tangan memohon kebaikan saat pertama kali melihat Ka'bah.",
  },
  {
    id: 'thawaf',
    stepNumber: 3,
    title: 'Doa Thawaf (Putaran 1–7 & Rukun Yamani – Hajar Aswad)',
    category: 'Thawaf',
    arabic:
      'بِسْمِ اللهِ وَاللهُ أَكْبَرُ ۞ رَبَّنَا آتِنَا فِي الدُّنْيَا حَسَنَةً وَفِي الْآخِرَةِ حَسَنَةً وَقِنَا عَذَابَ النَّارِ',
    latin:
      "Bismillaahi wallaahu akbar. Rabbanaa aatinaa fid-dunyaa hasanatan wa fil-aakhirati hasanatan wa qinaa 'adzaaban-naar.",
    translation:
      'Dengan menyebut nama Allah, Allah Maha Besar. Ya Tuhan kami, berilah kami kebaikan di dunia dan kebaikan di akhirat, serta lindungilah kami dari siksa api neraka.',
    audioUrl: '/audio/thawaf.mp3',
    durationLabel: '00:10',
    ustadzName: 'Ustadz Pembimbing Anidar Travel',
    manasikNote:
      'Dimulai sejajar Hajar Aswad (lampu hijau) sebanyak 7 putaran berlawanan arah jarum jam. Antara Rukun Yamani dan Hajar Aswad disunnahkan membaca doa sapu jagat.',
  },
  {
    id: 'zamzam',
    stepNumber: 4,
    title: 'Doa Minum Air Zamzam',
    category: 'Zamzam',
    arabic:
      'اَللَّهُمَّ إِنِّي أَسْأَلُكَ عِلْمًا نَافِعًا وَرِزْقًا وَاسِعًا وَشِفَاءً مِنْ كُلِّ دَاءٍ',
    latin:
      "Allaahumma innii as'aluka 'ilman naafi'an wa rizqan waasi'an wa syifaa'an min kulli daa'.",
    translation:
      'Ya Allah, sesungguhnya aku memohon kepada-Mu ilmu yang bermanfaat, rezeki yang luas, dan kesembuhan dari segala macam penyakit.',
    audioUrl: '/audio/zamzam.mp3',
    durationLabel: '00:07',
    ustadzName: 'Ustadz Pembimbing Anidar Travel',
    manasikNote:
      'Diminum setelah shalat sunnah 2 rakaat di belakang Maqam Ibrahim dengan menghadap kiblat dan niat tulus.',
  },
  {
    id: 'sai',
    stepNumber: 5,
    title: "Doa Sa'i (Bukit Shafa, Marwah & Lampu Hijau)",
    category: "Sa'i",
    arabic:
      'إِنَّ الصَّفَا وَالْمَرْوَةَ مِنْ شَعَائِرِ اللهِ ۞ رَبِّ اغْفِرْ وَارْحَمْ إِنَّكَ أَنْتَ الْأَعَزُّ الْأَكْرَمُ',
    latin:
      "Innash-shafaa wal-marwata min sya'aa'irillaah. Rabbighfir warham innaka antal-a'azzul-akram.",
    translation:
      'Sesungguhnya Shafa dan Marwah merupakan sebagian syiar (agama) Allah. Ya Tuhanku, ampunilah dan rahmatilah aku, sesungguhnya Engkaulah Yang Maha Perkasa lagi Maha Mulia.',
    audioUrl: '/audio/sai.mp3',
    durationLabel: '00:08',
    ustadzName: 'Ustadz Pembimbing Anidar Travel',
    manasikNote:
      'Dimulai dari Bukit Shafa menuju Marwah (hitungan 1) hingga berakhir di Marwah (hitungan 7). Jamaah pria berlari-lari kecil di area lampu hijau.',
  },
  {
    id: 'tahallul',
    stepNumber: 6,
    title: 'Doa Tahallul (Menggunting Rambut)',
    category: 'Tahallul',
    arabic:
      'اَلْحَمْدُ لِلَّهِ الَّذِي قَضَى عَنَّا نُسُكَنَا ۞ اَللَّهُمَّ زِدْنَا إِيمَانًا وَيَقِينًا وَعَوْنًا وَاغْفِرْ لَنَا',
    latin:
      "Alhamdulillaahil-ladzii qadhaa 'annaa nusukanaa. Allaahumma zidnaa iimaanan wa yaqiinan wa 'awnan waghfir lanaa.",
    translation:
      'Segala puji bagi Allah yang telah menunaikan ibadah manasik kami. Ya Allah, tambahkanlah kepada kami iman, keyakinan, dan pertolongan, serta ampunilah kami.',
    audioUrl: '/audio/tahallul.mp3',
    durationLabel: '00:09',
    ustadzName: 'Ustadz Pembimbing Anidar Travel',
    manasikNote:
      'Dilakukan di Bukit Marwah setelah selesai 7 kali perjalanan Sa’i sebagai tanda berakhirnya rangkaian ibadah umroh.',
  },
];

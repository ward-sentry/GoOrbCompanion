package campaign

// Ordered by the Domistae campaign guide. Area IDs come from Client.txt.
type Quest struct {
	Area, Zone, Reward, Task, Speaker string
	Action, Bonus                     string
	StoryID, Opens                    string
}

const Points = "+2 очка специализации оружия"

func story(id, area, zone, action, bonus, task, opens string) Quest {
	return Quest{Area: area, Zone: zone, Action: action, Bonus: bonus, Task: task, Reward: "Сюжет · " + action, StoryID: id, Opens: opens}
}

// Keep existing reward keys in campaign.json. Story steps can share their zone.
func (q Quest) Key() string {
	if q.StoryID != "" {
		return "story/" + q.StoryID
	}
	return q.Area
}

var Guide = []Quest{
	story("miller", "G1_1", "The Riverbank", "Убей Bloated Miller", "Вход в лагерь", "Убей The Bloated Miller и пройди за ним в Clearfell Encampment.", "G1_town G1_2 G1_4 G1_5 G1_6"),
	{"G1_2", "Clearfell", "+10% к сопротивлению холоду", "На севере убей Beira of the Rotten Pack. Используй Head of the Winter Wolf.", "Beira of the Rotten Pack", "Убей Beira", "+10% сопр. холоду", "", ""},
	story("rust", "G1_5", "The Red Vale", "3 обелиска · Rust King", "Три руны", "В The Grelwood поговори с Уной. У трёх Obelisks of Rust забери Runed Girdle, Guard и Skull Cap. На последнем убей The Rust King. Вернись к Ренли.", "G1_7"),
	story("spikes", "G1_town", "Clearfell Encampment", "Отдай руны Ренли", "Runed Spikes", "Передай Ренли три рунных предмета и забери шипы. Возвращайся в The Grelwood.", "G1_7"),
	story("hood", "G1_4", "The Grelwood", "3 печати · Уна", "Hooded One", "У дерева активируй шипами все три Runic Seals. Поговори с Уной, чтобы освободить Hooded One.", "G1_7"),
	story("una", "G1_6", "The Grim Tangle", "Позови Уну", "Путь к кладбищу", "После освобождения Hooded One позови Уну у преграды. Иди в Cemetery of the Eternals.", "G1_7 G1_8 G1_9"),
	story("draven", "G1_8", "Mausoleum of the Praetor", "Убей Draven", "Часть ключа", "На кладбище поговори с Lachlann. В мавзолее убей Draven и забери его часть Memorial Key.", "G1_11"),
	story("asinia", "G1_9", "Tomb of the Consort", "Убей Asinia", "Часть ключа", "Во второй гробнице убей Asinia и забери её часть Memorial Key. Обе гробницы можно пройти в любом порядке.", "G1_11"),
	story("gate", "G1_7", "Cemetery of the Eternals", "Ворота · Lachlann", "Hunting Grounds", "С двумя частями ключа открой Memorial Gate рядом с Lachlann. Убей его, забери кольцо и пройди в Hunting Grounds.", "G1_11 G1_12 G1_13_1 G1_13_2"),
	{"G1_11", "Hunting Grounds", Points, "Убей The Crowbell и прочитай книгу специализации.", "The Crowbell", "Убей Crowbell", "+2 очка оружия", "", ""},
	{"G1_12", "Freythorn", "+30 духа", "Очисти малые алтари. У большого убей The King in the Mists и используй череп.", "The King in the Mists", "Убей короля туманов", "+30 духа", "", ""},
	{"G1_13_1", "Ogham Farmlands", Points, "В доме у контрольной точки найди Una’s Lute. Верни лютню Уне в лагере и прочитай книгу.", "", "Верни лютню Уне", "+2 очка оружия", "", ""},
	{"G1_13_2", "Ogham Village", "Salvage Bench", "Первый герой. Забери Smithing Tools в доме и отнеси их Ренли в лагерь.", "", "Инструменты Ренли", "Верстак", "", ""},
	story("executioner", "G1_13_2", "Ogham Village", "Убей Палача", "Рычаг · Leitis", "После The Executioner поднимись наверх, потяни рычаг и поговори с Leitis. Пройди в The Manor Ramparts.", "G1_14 G1_15"),
	{"G1_15", "Ogham Manor", "+20 к максимуму здоровья", "На первом этаже убей Candlemass и используй Candlemass’ Essence.", "Candlemass, the Living Rite", "Убей Candlemass", "+20 здоровья", "", ""},
	story("geonor", "G1_15", "Ogham Manor", "Убей Geonor", "Акт II", "Спустись вниз и убей графа. В лагере у Hooded One выбери Follow the Beast’s Trail.", "G2_1"),
	story("rath", "G2_1", "Vastiri Outskirts", "Убей Rathbreaker", "Караван", "Поговори с Hooded One. Убей Rathbreaker, вернись к Zarka и войди в караван.", "G2_town G2_10_1 G2_10_2"),
	story("risu", "G2_10_2", "Mawdun Mine", "Убей Rudja · Risu", "Освободи Risu", "Через Mawdun Quarry пройди в шахту. Убей Rudja, поговори с Risu в клетке, затем с ней и Asala в караване.", "G2_2"),
	story("seal", "G2_2", "Traitor's Passage", "Открой печати", "Halani Gates", "Активируй дверь Ancient Seal и рунические печати. Поднимись по лестнице к воротам.", "G2_3"),
	story("halani", "G2_3", "The Halani Gates", "Asala · Jamanra", "Путь к рогу", "Позови Asala открыть ворота, победи Jamanra. Спустись к контрольной точке, вернись в караван и поговори с Asala и Zarka.", "G2_4_1 G2_5_1 G2_6 G2_5_2 G2_7 G2_4_3"),
	story("tusks", "G2_5_2", "The Bone Pits", "Iktab и Ekbab", "Бивни для Zarka", "Через Mastodon Badlands доберись до The Bone Pits. Убей обоих боссов, забери Mastodon Tusks и отдай Zarka.", "G2_8"),

	{"G2_4_1", "Keth", Points, "В Venom Pit убей Kabala и прочитай книгу. Подбери реликвию клана Кабалы со змей.", "Kabala, Constrictor Queen", "Убей Kabala", "+2 очка оружия", "", ""},
	story("water", "G2_4_3", "Buried Shrines", "Убей Azarian", "Эссенция воды", "Через Keth и The Lost City дойди до Heart of Keth. Убей Azarian, поговори с Halani, используй Everburning Cinders. Эссенцию отдай Zarka.", "G2_8"),
	{"G2_6", "Valley of the Titans", "+1 ячейка оберега и бонус", "Вставь в медальон реликвии из Keth и The Bone Pits. Выбери бонус.", "", "Вставь реликвии", "+1 оберег", "", ""},
	story("titans", "G2_6", "Valley of the Titans", "3 древние печати", "The Titan Grotto", "Найди три Ancient Seals по краям долины. Алтарь двух реликвий даёт отдельный бонус.", "G2_7"),
	story("ruby", "G2_7", "The Titan Grotto", "Убей Zalmarath", "Огненный рубин", "Забери Flame Ruby. Отдай Zarka рубин, бивни и эссенцию воды для Horn of the Vastiri.", "G2_8"),
	story("horn", "G2_town", "The Ardura Caravan", "Протруби в рог", "Путь в Deshar", "У Asala выбери Traitor’s Passage, останься на караване. Протруби в рог наверху, поговори с Asala и отправляйся в Deshar.", "G2_8 G2_9_1 G2_9_2"),
	{"G2_8", "Deshar", Points, "У башни найди Fallen Dekhara. Отнеси Final Letter Шамбрин в караван и прочитай книгу.", "", "Письмо Шамбрин", "+2 очка оружия", "", ""},
	{"G2_9_2", "The Spires of Deshar", "+10% к сопротивлению молнии", "Активируй святилище Sisters of Garukhan.", "", "Алтарь сестёр", "+10% сопр. молнии", "", ""},
	story("tor", "G2_9_2", "The Spires of Deshar", "Убей Tor Gul", "Дредноут", "Победи Tor Gul, вернись в караван и дважды поговори с Asala.", "G2_12"),
	story("jamanra", "G2_12", "Dreadnought", "Убей Jamanra", "Акт III", "Убей Jamanra, the Abomination. Выйди из каравана к Hooded One. У Asala выбери Travel to the Sandswept Marsh.", "G3_1"),
	{"G2_13", "Trial of the Sekhemas", "Первое восхождение", "Возьми барью у Balbala в Traitor’s Passage. Пройди испытание и используй алтарь.", "", "", "", "", ""},

	{"G3_3", "Jungle Ruins", Points, "Убей Mighty Silverfist и прочитай книгу специализации.", "Mighty Silverfist", "Убей Silverfist", "+2 очка оружия", "", ""},
	{"G3_4", "The Venom Crypts", "Постоянный бонус на выбор", "Найди Orok Poison на теле. Отдай яд Серви в лагере и выбери награду.", "", "Отдай яд Серви", "Выбор бонуса", "", ""},
	{"G3_10", "The Trial of Chaos", "Второе восхождение", "Войди через Chimeral Wetlands. Пройди испытание и используй алтарь.", "The Trialmaster", "", "", "", ""},
	story("chimera", "G3_5", "Chimeral Wetlands", "Убей химеру", "Путь в мастерскую", "В Infested Barrens поговори с Alva. В Chimeral Wetlands убей Xyclucian и пройди за боссом в Machinarium.", "G3_6_1"),
	story("small", "G3_6_1", "Jiquani's Machinarium", "Ядра на алтари", "Jiquani’s Sanctum", "Позови Alva. Установи Small Soul Core у неё и ещё одно у двери в Sanctum. Дверь Blackjaw нужна отдельно для сопротивления.", "G3_6_2"),
	{"G3_6_1", "Jiquani's Machinarium", "+10% к сопротивлению огню", "Открой дверь Blackjaw, убей его и используй Flame Core.", "BlackJaw", "Убей Blackjaw", "+10% сопр. огню", "", ""},
	story("core", "G3_6_2", "Jiquani's Sanctum", "2 ядра · Zicoatl", "Большое ядро", "Запитай оба генератора Medium Soul Cores. У входа активируй Large Soul Core, убей Zicoatl и забери ядро.", "G3_2_2"),
	story("altar", "G3_3", "Jungle Ruins", "Ядро на алтарь", "Matlan Waterways", "Вернись в Jungle Ruins. Вставь Large Soul Core в Stone Altar для открытия водных путей.", "G3_2_2"),
	story("drain", "G3_2_2", "The Matlan Waterways", "Пройди по плитам", "Осуши проход", "Пройди по нажимным плитам до конца. В лагере спустись к Alva и выйди в The Drowned City.", "G3_8 G3_9 G3_11"),
	{"G3_7", "The Azak Bog", "+30 духа", "Убей Ignagduk, the Bog Witch и используй Gemrot Skull.", "Ignagduk, the Bog Witch", "Убей Ignagduk", "+30 духа", "", ""},
	{"G3_9", "The Molten Vault", "Forgemaster’s Bench", "Первый герой. Убей Mektul и верни молот Освальду.", "Mektul, the Forgemaster", "Молот Освальду", "Верстак", "", ""},
	story("idol", "G3_11", "Apex of Filth", "Убей Queen of Filth", "Идол для храма", "Забери Temple Door Idol. В лагере спустись к Alva и открой дверь за ней.", "G3_12"),
	story("kopec", "G3_12", "Temple of Kopec", "Убей Ketzuli", "Врата в Utzaal", "Наверху убей Ketzuli, поговори с Alva. В лагере используй Gateway и спустись в Utzaal.", "G3_14"),
	story("viper", "G3_14", "Utzaal", "Убей Viper Napuatzi", "Вход в Aggorat", "Победи Viper Napuatzi и войди в Aggorat.", "G3_16 G3_17"),
	{"G3_16", "Aggorat", Points, "Добудь Sacrificial Heart в Utzaal или Aggorat. Положи на алтарь и пронзи кинжалом.", "", "Пронзи сердце", "+2 очка оружия", "", ""},
	story("doryani", "G3_17", "The Black Chambers", "Убей Doryani", "Акт IV", "После боя вернись в лагерь. Поговори с Doryani дважды, затем с Alva, Hooded One и снова Alva.", "G4_town"),
	story("ship", "G4_town", "Kingsmarch", "Rog → Makoru", "Доступ к островам", "Поговори с Doryani, Alva и Rog. Отдай Boat Charter капитану Makoru на корабле.", "G4_1_1 G4_2_1 G4_3_1 G4_5_1 G4_7"),

	{"G4_3_1", "Whakapanu Island", "Постоянный бонус на выбор", "В Shark Pit убей Great White One. Передай плавник Kaimana.", "", "Плавник Kaimana", "Выбор бонуса", "", ""},
	story("diamora", "G4_3_2", "Singing Caverns", "Убей Diamora", "Фрагмент", "Через Whakapanu Island войди в пещеры, победи Diamora и поговори с Hooded One.", "G4_10"),
	story("shrike", "G4_7", "Shrike Island", "Scourge of the Skies", "Фрагмент", "Убей Scourge of the Skies, поговори с Hooded One. Острова можно проходить в разном порядке.", "G4_10"),
	story("prison", "G4_5_2", "Solitary Confinement", "Убей The Prisoner", "Фрагмент", "В Abandoned Prison найди вход в Solitary Confinement. Убей The Prisoner и поговори с Hooded One.", "G4_10"),
	story("matiki", "G4_1_2", "Volcanic Warrens", "Krutog · клетка", "Освободи Matiki", "Через Isle of Kin дойди до Krutog. Убей его, открой клетку Matiki и поговори с ним на корабле.", "G4_4_1 G4_4_2 G4_4_3"),
	{"G4_town", "Kingsmarch", "Убежище и торговля", "Поговори с Ange, зачисти Shoreline Hideout и снова поговори с ней.", "", "Помоги Ange", "Убежище", "", ""},
	story("well", "G4_4_1", "Eye of Hinekora", "Колодец · 3 теста", "Halls of the Dead", "Встреть Matiki у колодца, активируй его и пройди испытания Kaom, Maata и Rakiata.", "G4_4_2 G4_4_3"),
	{"G4_4_1", "Eye of Hinekora", "+5% к максимуму маны", "Почти память у алтаря в Silent Hall и поговори с Navali.", "", "Алтарь Silent Hall", "+5% маны", "", ""},
	{"G4_4_2", "Halls of the Dead", "Татуировки на выбор", "Пройди три испытания и забери татуировки. Выбирай сопротивления или характеристики.", "", "Три испытания", "Татуировки", "", ""},
	{"G4_4_3", "Trial of the Ancestors", Points, "Победи Yama the White и отдай Silver Coin Навали.", "Yama The White", "Монета Навали", "+2 очка оружия", "", ""},
	{"G4_2_2", "Journey's End", Points, "Убей Captain Hartlin, поговори с Freya. Вернись к Tujen в Kingsmarch за книгой.", "Captain Hartlin", "Убей Hartlin", "+2 очка оружия", "", ""},
	story("arastas", "G4_8b", "Arastas", "Щит · Torvian", "The Excavation", "Следуй за Lorandis, уничтожь щит и победи Torvian.", "G4_10"),
	story("forge", "G4_10", "The Excavation", "Убей Benedictus", "Путь в Ngakanu", "У Precursor Forge убей Benedictus. Поговори с Hooded One, затем с Rhodri в Kingsmarch.", "G4_11_1a G4_11_1b G4_11_2"),
	story("tavakai", "G4_11_2", "Heart of the Tribe", "Убей Tavakai", "Акт V", "Пройди через Ngakanu. После боя поговори с Tavakai, затем с Hooded One и Makoru для отплытия в Oriath.", "G5_1"),
	story("harbour", "G5_1", "Oriath Harbour", "Cedrus · Odyg", "The Hideaway", "Освободи Stranded Man у Turncoat’s Landing, поговори с ним. Убей Odyg и поднимись по ступеням.", "G5_town G5_2 G5_3_1"),

	{"G5_3_1", "The Cisterns", "+5% к максимуму здоровья", "Уничтожь гнёзда у колеса. Вернись к Elwynian в The Hideaway и выпей Mysterious Vial.", "", "Очисти колесо", "+5% здоровья", "", ""},
	story("vermin", "G5_3_1", "The Cisterns", "Убей Vermin Lord", "Plaza of Patrons", "Убей The Vermin Lord и поднимись по лестнице на площадь.", "G5_5 G5_6"),
	{"G5_6", "The Grand Arena", Points, "Убей Thrax, забери Veronica и отдай её Cedrus в The Hideaway. Прочитай книгу.", "Thrax, Cyclops of Trarthus", "Верни Veronica", "+2 очка оружия", "", ""},
	story("innocence", "G5_7", "Eternal Pantheon", "Позови Cedrus", "Храм Innocence", "В Temple of Innocence вызови Cedrus и Hooded One, поговори с Innocence и иди в The Hallowed Tombs.", "G5_8_1 G5_8_2 G5_9 G5_10"),
	{"G5_8_2", "Blighted Crypt", "+40 духа", "Разрушь Heart of the Blight, убей Blighted Revulsion и используй Gemcrust Skull.", "", "Убей Revulsion", "+40 духа", "", ""},
	{"G5_4", "Den of Pleasure", Points, "В Theater of Flesh убей Armando и прочитай книгу специализации.", "Armando, the Showman", "Убей Armando", "+2 очка оружия", "", ""},
	story("estate", "G5_10", "Fallen Estates", "Cedrus и Elwynian", "Открой ворота", "У Sealed Gate позови Cedrus и Elwynian, чтобы пройти в Estate of the High Templar.", "G5_11"),
	story("busts", "G5_11", "Estate of the High Templar", "4 бюста · Siro", "The Undercroft", "Возьми по два бюста на каждом этаже. Установи их в Dining Hall и убей Siro.", "G5_12 G5_13"),
	story("cradle", "G5_13", "Cradle of the Nine", "Essie · Paulius", "Саркофаг", "Позови Cedrus, дождись церемонии. Поговори с Essie, убей Paulius, осмотри саркофаг и поговори с Innocence и Hooded One.", "G5_14"),
	story("nero", "G5_14", "The Procession Hall", "Убей Nero", "Noble Terraces", "Убей Nero в Pulpit of Tomorrow и пройди на террасы.", "G5_15"),
	story("magnus", "G5_15", "Noble Terraces", "Magnus · рычаг", "Морские ворота", "После речи Lumerius убей Magnus у Gatehouse, потяни рычаг и открой Sea Gate.", "G5_16"),
	story("lumerius", "G5_16", "Square of the Saviour", "Убей Lumerius", "Акт VI", "Поговори с Hooded One у точки перехода, убей Lumerius и дождись сцены с Oriana.", "G6_town"),
	story("asala", "G6_2", "Asala's Dream", "Asala · кокон", "Освободи Asala", "Из Corrupted Expanse войди в сон, победи Asala, открой кокон и поговори с ней.", "G6_5"),
	story("prodigium", "G6_3", "Doryani's Dream", "Doryani · кокон", "Освободи Doryani", "Победи Doryani, открой кокон и поговори с ним.", "G6_5"),
	story("legacy", "G6_4", "Tavakai's Dream", "Tavakai · кокон", "Освободи Tavakai", "Победи Tavakai и открой кокон. После трёх снов поговори с Hooded One у точки перехода.", "G6_5"),

	{"G6_5", "Oriana's Dream", Points, "В Church of the Fractured убей Oriana и прочитай книгу специализации.", "Oriana, the Fractured", "Убей Oriana", "+2 очка оружия", "", ""},
	story("membrane", "G6_6_1", "Domain of the Beast", "Открой мембрану", "Nexus of Nightmare", "После Oriana выйди через пролом в стене церкви. В конце зоны открой Loose Membrane.", "G6_6_2"),
	story("beast", "G6_6_2", "Nexus of Nightmare", "Убей The Beast", "Финал кампании", "Открой мембрану, победи The Beast, открой сундук и поговори с Doryani. На карте выбери The Ziggurat Refuge.", "G_Endgame_Town"),
	{"G_Endgame_Town", "The Ziggurat Refuge", Points, "После Nexus of Nightmare поговори с Doryani, спустись за ним и поговори ещё раз.", "", "Иди к Doryani", "+2 очка оружия", "", ""},
}

func Act(area string) int {
	if area == "G_Endgame_Town" {
		return 6
	}
	if len(area) > 2 && area[0] == 'G' && area[1] >= '1' && area[1] <= '6' && area[2] == '_' {
		return int(area[1] - '0')
	}
	return 0
}

var Steps = map[string]string{
	"G1_town": "Выйди в Clearfell. Если уже собрал руны, забери шипы у Ренли и вернись в The Grelwood.",
	"G1_2":    "Из Clearfell иди в The Grelwood. Mud Burrow для постоянных наград не нужен.",
	"G1_11":   "Из Hunting Grounds зайди в Freythorn за духом, затем вернись и иди на Ogham Farmlands.",
	"G1_12":   "Вернись в Hunting Grounds. Следующий выход ведёт на Ogham Farmlands.",
	"G1_13_1": "Отнеси лютню Уне в лагерь. С фермы пройди в Ogham Village.",
	"G1_13_2": "После Палача иди через The Manor Ramparts в Ogham Manor.",
	"G2_4_1":  "Реликвия со змей нужна для алтаря в Valley of the Titans.",
	"G2_8":    "Через Path of Mourning иди к святилищу в The Spires of Deshar.",
	"G2_9_1":  "Следующая зона — The Spires of Deshar. Ищи святилище сестёр.",
	"G3_3":    "В Jungle Ruins найди вход в The Venom Crypts за постоянным бонусом.",
	"G3_2_2":  "Найди выход в The Azak Bog за дополнительным духом.",
	"G4_4_1":  "Продолжай путь в Halls of the Dead за татуировками.",
	"G4_4_2":  "После испытаний иди в Trial of the Ancestors за очками.",
	"G5_5":    "У ворот The Grand Arena позови Cedrus и возьми Dear Veronica.",
	"G5_8_1":  "Ищи путь в Blighted Crypt за дополнительным духом.",
	"G6_1":    "После первых трёх снов войди в Oriana’s Dream.",
	"G1_1":    "Пройди берег до лагеря, затем выйди в Clearfell.",
	"G1_3":    "Вернись в Clearfell и иди в The Grelwood.",
	"G1_4":    "Иди в The Red Vale за тремя рунами. С шипами Ренли открой печати и иди в The Grim Tangle.",
	"G1_5":    "Собери 3 руны у обелисков. Ренли даст шипы для печатей в The Grelwood.",
	"G1_6":    "Позови Уну и пройди к Cemetery of the Eternals.",
	"G1_7":    "Собери ключ у Draven и Asinia. Открой ворота, убей Lachlann и иди в Hunting Grounds.",
	"G1_8":    "Убей Draven. Вторую часть ключа ищи в Tomb of the Consort.",
	"G1_9":    "Убей Asinia и вернись к воротам на кладбище.",
	"G1_14":   "Пройди через укрепления в Ogham Manor.",
	"G2_2":    "Убей Balbala и забери барью для восхождения.",
	"G2_5_2":  "С гиен выбей Sun Clan Relic для Valley of the Titans.",
	"G3_5":    "Найди вход в The Temple of Chaos для восхождения.",
	"G3_14":   "Собери Sacrificial Heart для алтаря в Aggorat.",
	"G4_2_1":  "Поговори с Tujen и иди в Journey’s End.",
	"G5_2":    "За приютом найди вход в The Cisterns.",
	"G6_6_2":  "После босса открой на карте The Ziggurat Refuge.",
}

func ByArea(id string) int {
	for i, q := range Guide {
		if q.Area == id && q.StoryID == "" {
			return i
		}
	}
	return -1
}

// Only infer the source in a matching area or at a known turn-in.
func pointsSource(area string) string {
	switch area {
	case "G1_town":
		return "G1_13_1"
	case "G2_town":
		return "G2_8"
	case "G4_town":
		return "G4_2_2"
	case "G5_town":
		return "G5_6"
	}
	if i := ByArea(area); i >= 0 && Guide[i].Reward == Points {
		return area
	}
	return ""
}

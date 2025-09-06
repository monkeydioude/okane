package main

import (
	"fmt"
	"math"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/plotutil"
	"gonum.org/v1/plot/vg"
)

func main() {
	// English
	// See README.md for a description of the variables below

	// Mandarin Chinese (简体中文)
	// 请参阅 README.md 以获取下面变量的说明

	// Hindi (हिन्दी)
	// नीचे दिए गए वेरिएबल्स के विवरण के लिए README.md देखें

	// Spanish (Español)
	// Consulte README.md para una descripción de las variables a continuación

	// French (Français)
	// Voir README.md pour une description des variables ci-dessous

	// Arabic (العربية)
	// راجع README.md للحصول على وصف للمتغيرات أدناه

	// Bengali (বাংলা)
	// নিচের ভেরিয়েবলগুলির বর্ণনার জন্য README.md দেখুন

	// Portuguese (Português)
	// Veja README.md para uma descrição das variáveis abaixo

	// Russian (Русский)
	// См. README.md для описания приведённых ниже переменных

	// Urdu (اردو)
	// نیچے دیے گئے ویری ایبلز کی وضاحت کے لیے README.md دیکھیں

	// Indonesian (Bahasa Indonesia)
	// Lihat README.md untuk deskripsi variabel di bawah ini

	// German (Deutsch)
	// Siehe README.md für eine Beschreibung der untenstehenden Variablen

	// Japanese (日本語)
	// 変数の説明については README.md を参照してください

	// Swahili (Kiswahili)
	// Tazama README.md kwa maelezo ya vigezo vilivyo hapa chini

	// Marathi (मराठी)
	// खालील चलांचे वर्णनासाठी README.md पहा

	// Telugu (తెలుగు)
	// కింద ఉన్న వేరియబుల్స్ వివరణ కోసం README.md చూడండి

	// Turkish (Türkçe)
	// Aşağıdaki değişkenlerin açıklaması için README.md dosyasına bakın

	// Tamil (தமிழ்)
	// கீழே உள்ள மாறிகளின் விளக்கத்திற்காக README.md ஐப் பார்க்கவும்

	// Italian (Italiano)
	// Vedi README.md per una descrizione delle variabili sottostanti

	// Korean (한국어)
	// 아래 변수들의 설명은 README.md를 참조하세요

	// Vietnamese (Tiếng Việt)
	// Xem README.md để biết mô tả về các biến dưới đây

	var (
		P    float64 = 2000
		r    float64 = 0.0373
		n    int     = 5
		maxT int     = 1
		C    float64 = 2000
	)

	p := plot.New()

	p.Title.Text = "compound"
	p.X.Label.Text = "t"
	p.Y.Label.Text = "A"

	ptsStatic := make(plotter.XYs, int(maxT+1))
	ptsContrib := make(plotter.XYs, int(maxT+1))
	for t := range maxT + 1 {
		ft := float64(t)
		ptsStatic[t].X = ft
		ptsStatic[t].Y = compoundWithStaticAmount(P, r, n, ft)
		ptsContrib[t].X = ft
		ptsContrib[t].Y = compoundWithContributions(P, C, r, n, ft)
		fmt.Printf("static: start=%f, num of period=%d, compounded times=%d, amount=%f, gain=%f\n", P, t, n, ptsStatic[t].Y, ptsStatic[t].Y-P)
		fmt.Printf("contrib: start=%f, contrib=%f, total contrib=%f, num of period=%d, compounded times=%d, amount=%f, gain=%f\n", P, C, C*float64(n*t), t, n, ptsContrib[t].Y, ptsContrib[t].Y-P-(C*float64(n*t)))
	}
	err := plotutil.AddLinePoints(p, ptsStatic, ptsContrib)
	if err != nil {
		panic(err)
	}

	// Save the plot to a PNG file.
	if err := p.Save(4*vg.Inch, 4*vg.Inch, "points.png"); err != nil {
		panic(err)
	}
}

func compoundWithStaticAmount(P, r float64, n int, t float64) float64 {
	nf := float64(n)
	return P * math.Pow((1+(r/nf)), nf*t)
}

func compoundWithContributions(P, C, r float64, n int, t float64) float64 {
	nf := float64(n)
	// compound growth of regular contributions
	contributionsGrowth := C * (math.Pow(1+(r/nf), nf*t) - 1) / (r / nf)

	return compoundWithStaticAmount(P, r, n, t) + contributionsGrowth
}

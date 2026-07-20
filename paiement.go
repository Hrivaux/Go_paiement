package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

const tauxBTCEuro = 50_000.0

var (
	ErrMontantInvalide  = errors.New("le montant doit être un nombre strictement positif")
	ErrSoldeInsuffisant = errors.New("solde insuffisant")
	ErrPayeurInvalide   = errors.New("payeur invalide")
	ErrMonnaieNonGeree  = errors.New("monnaie non gérée")
)

// Payeur représente tout moyen capable de régler un montant en euros.
type Payeur interface {
	Payer(montant float64) (string, error)
}

// CarteCredit représente une carte bancaire et son solde disponible en euros.
type CarteCredit struct {
	Numero    string
	Titulaire string
	Solde     float64
}

// Payer débite le montant et confirme la transaction avec les quatre derniers
// chiffres de la carte.
func (cc *CarteCredit) Payer(montant float64) (string, error) {
	if cc == nil {
		return "", ErrPayeurInvalide
	}
	if err := verifierMontant(montant); err != nil {
		return "", err
	}
	if montant > cc.Solde {
		return "", fmt.Errorf("%w (solde : %.2f€, montant : %.2f€)", ErrSoldeInsuffisant, cc.Solde, montant)
	}

	cc.Solde -= montant
	return fmt.Sprintf("Transaction CB #%s confirmée", quatreDerniersChiffres(cc.Numero)), nil
}

// PayPal représente un compte PayPal et son solde en euros.
type PayPal struct {
	Email string
	Solde float64
}

// Payer débite le compte PayPal.
func (p *PayPal) Payer(montant float64) (string, error) {
	if p == nil {
		return "", ErrPayeurInvalide
	}
	if err := verifierMontant(montant); err != nil {
		return "", err
	}
	if montant > p.Solde {
		return "", fmt.Errorf("%w (solde : %.2f€, montant : %.2f€)", ErrSoldeInsuffisant, p.Solde, montant)
	}

	p.Solde -= montant
	return fmt.Sprintf("Paiement PayPal de %.2f€ vers %s", montant, p.Email), nil
}

// Crypto représente un portefeuille. Solde est exprimé dans la cryptomonnaie
// indiquée par Monnaie. L'exercice utilise le bitcoin au taux de 1 BTC = 50 000€.
type Crypto struct {
	Adresse string
	Solde   float64
	Monnaie string
}

// Payer convertit le montant en BTC, l'arrondit au millième puis le débite.
func (c *Crypto) Payer(montant float64) (string, error) {
	if c == nil {
		return "", ErrPayeurInvalide
	}
	if err := verifierMontant(montant); err != nil {
		return "", err
	}

	monnaie := strings.ToUpper(strings.TrimSpace(c.Monnaie))
	if monnaie == "" {
		monnaie = "BTC"
	}
	if monnaie != "BTC" {
		return "", fmt.Errorf("%w : %s", ErrMonnaieNonGeree, c.Monnaie)
	}

	quantite := math.Round(montant/tauxBTCEuro*1000) / 1000
	if quantite > c.Solde {
		return "", fmt.Errorf("%w (solde : %.3f BTC, montant : %.3f BTC)", ErrSoldeInsuffisant, c.Solde, quantite)
	}

	c.Solde -= quantite
	return fmt.Sprintf("Paiement crypto de %.3f BTC (%.2f€) depuis %s", quantite, montant, c.Adresse), nil
}

// ProcesserPanier calcule le total, indique le moyen de paiement grâce à un
// type switch, puis tente le paiement.
func ProcesserPanier(payeur Payeur, articles []float64) {
	total := 0.0
	for _, prix := range articles {
		total += prix
	}

	fmt.Printf("Total du panier : %.2f€\n", total)
	fmt.Printf("Mode utilisé : %s\n", modePaiement(payeur))

	if payeur == nil {
		fmt.Printf("Paiement refusé : %v\n", ErrPayeurInvalide)
		return
	}

	confirmation, err := payeur.Payer(total)
	if err != nil {
		fmt.Printf("Paiement refusé : %v\n", err)
		return
	}
	fmt.Println(confirmation)
}

func modePaiement(payeur Payeur) string {
	switch p := payeur.(type) {
	case *CarteCredit:
		numero := numeroCompact(p)
		switch {
		case strings.HasPrefix(numero, "4"):
			return "carte bancaire Visa"
		case strings.HasPrefix(numero, "5"), strings.HasPrefix(numero, "2"):
			return "carte bancaire Mastercard"
		default:
			return "carte bancaire"
		}
	case *PayPal:
		return "PayPal"
	case *Crypto:
		return "cryptomonnaie"
	default:
		return "inconnu"
	}
}

func verifierMontant(montant float64) error {
	if montant <= 0 || math.IsNaN(montant) || math.IsInf(montant, 0) {
		return fmt.Errorf("%w : %v", ErrMontantInvalide, montant)
	}
	return nil
}

func quatreDerniersChiffres(numero string) string {
	numero = strings.NewReplacer(" ", "", "-", "").Replace(numero)
	if len(numero) <= 4 {
		return numero
	}
	return numero[len(numero)-4:]
}

func numeroCompact(carte *CarteCredit) string {
	if carte == nil {
		return ""
	}
	return strings.NewReplacer(" ", "", "-", "").Replace(carte.Numero)
}

// Vérifications statiques : ces trois pointeurs satisfont bien Payeur.
var (
	_ Payeur = (*CarteCredit)(nil)
	_ Payeur = (*PayPal)(nil)
	_ Payeur = (*Crypto)(nil)
)

func main() {
	carte := &CarteCredit{
		Numero:    "4970 1234 5678 9012",
		Titulaire: "Alice Martin",
		Solde:     500,
	}
	ProcesserPanier(carte, []float64{49.99, 25, 10})
}

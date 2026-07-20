package main

import (
	"bytes"
	"errors"
	"io"
	"math"
	"os"
	"strings"
	"testing"
)

func TestCarteCreditPayer(t *testing.T) {
	carte := &CarteCredit{Numero: "4970 1234 5678 9012", Solde: 100}

	confirmation, err := carte.Payer(30)
	if err != nil {
		t.Fatalf("Payer() a retourné une erreur : %v", err)
	}
	if confirmation != "Transaction CB #9012 confirmée" {
		t.Fatalf("confirmation inattendue : %q", confirmation)
	}
	if carte.Solde != 70 {
		t.Fatalf("solde obtenu %.2f, attendu 70.00", carte.Solde)
	}
}

func TestCarteCreditRefuseUnSoldeInsuffisantSansDebiter(t *testing.T) {
	carte := &CarteCredit{Numero: "1234", Solde: 20}

	_, err := carte.Payer(25)
	if !errors.Is(err, ErrSoldeInsuffisant) {
		t.Fatalf("erreur obtenue %v, attendu ErrSoldeInsuffisant", err)
	}
	if carte.Solde != 20 {
		t.Fatalf("le solde a été modifié malgré le refus : %.2f", carte.Solde)
	}
}

func TestPayPalPayer(t *testing.T) {
	compte := &PayPal{Email: "client@example.com", Solde: 80}

	confirmation, err := compte.Payer(12.50)
	if err != nil {
		t.Fatalf("Payer() a retourné une erreur : %v", err)
	}
	if confirmation != "Paiement PayPal de 12.50€ vers client@example.com" {
		t.Fatalf("confirmation inattendue : %q", confirmation)
	}
	if compte.Solde != 67.50 {
		t.Fatalf("solde obtenu %.2f, attendu 67.50", compte.Solde)
	}
}

func TestCryptoConvertitArronditEtDebite(t *testing.T) {
	portefeuille := &Crypto{Adresse: "bc1-test", Solde: 0.010, Monnaie: "BTC"}

	confirmation, err := portefeuille.Payer(125)
	if err != nil {
		t.Fatalf("Payer() a retourné une erreur : %v", err)
	}
	if confirmation != "Paiement crypto de 0.003 BTC (125.00€) depuis bc1-test" {
		t.Fatalf("confirmation inattendue : %q", confirmation)
	}
	if math.Abs(portefeuille.Solde-0.007) > 1e-12 {
		t.Fatalf("solde obtenu %.3f, attendu 0.007", portefeuille.Solde)
	}
}

func TestMontantsInvalides(t *testing.T) {
	tests := []float64{0, -1, math.NaN(), math.Inf(1)}
	for _, montant := range tests {
		carte := &CarteCredit{Solde: 100}
		if _, err := carte.Payer(montant); !errors.Is(err, ErrMontantInvalide) {
			t.Errorf("Payer(%v) : erreur %v, attendu ErrMontantInvalide", montant, err)
		}
	}
}

func TestProcesserPanier(t *testing.T) {
	carte := &CarteCredit{Numero: "4970 0000 0000 1234", Solde: 100}
	sortie := capturerSortie(t, func() {
		ProcesserPanier(carte, []float64{10, 15.50})
	})

	attendus := []string{
		"Total du panier : 25.50€",
		"Mode utilisé : carte bancaire Visa",
		"Transaction CB #1234 confirmée",
	}
	for _, attendu := range attendus {
		if !strings.Contains(sortie, attendu) {
			t.Errorf("sortie absente %q dans :\n%s", attendu, sortie)
		}
	}
}

func capturerSortie(t *testing.T, action func()) string {
	t.Helper()

	lecture, ecriture, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	ancienneSortie := os.Stdout
	os.Stdout = ecriture
	defer func() { os.Stdout = ancienneSortie }()

	action()
	if err := ecriture.Close(); err != nil {
		t.Fatal(err)
	}

	var tampon bytes.Buffer
	if _, err := io.Copy(&tampon, lecture); err != nil {
		t.Fatal(err)
	}
	if err := lecture.Close(); err != nil {
		t.Fatal(err)
	}
	return tampon.String()
}

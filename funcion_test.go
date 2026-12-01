package main

import (
	"testing"
	"time"
)

func TestScheduler(t *testing.T) {

	fechaFija := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)

	generalEspero10Min := &Paciente{EsperandoDesde: fechaFija.Add(-10 * time.Minute), Prioridad: "G"}
	prioritarioRecienLLegado := &Paciente{EsperandoDesde: fechaFija, Prioridad: "P"}

	generalCorto := &Paciente{EsperandoDesde: fechaFija.Add(-5 * time.Minute), Prioridad: "G"}
	prioritarioCorto := &Paciente{EsperandoDesde: fechaFija, Prioridad: "P"}

	generalLargo := &Paciente{EsperandoDesde: fechaFija.Add(-40 * time.Minute), Prioridad: "G"}
	prioritarioLargo := &Paciente{EsperandoDesde: fechaFija.Add(-2 * time.Minute), Prioridad: "P"}

	generalLimite := &Paciente{EsperandoDesde: fechaFija.Add(-45 * time.Minute), Prioridad: "G"}
	priotarioLimite := &Paciente{EsperandoDesde: fechaFija.Add(-5 * time.Minute), Prioridad: "P"}

	casos := []struct {
		nombreCaso  string
		general     *Paciente
		prioritario *Paciente
		ahora       time.Time
		esperado    *Paciente
	}{
		{
			nombreCaso:  "En empate en puntaje se selecciona el prioritario",
			general:     generalEspero10Min,
			prioritario: prioritarioRecienLLegado,
			ahora:       fechaFija,
			esperado:    prioritarioRecienLLegado,
		}, {
			nombreCaso:  "Prioritario gana en espera corta",
			general:     generalCorto,
			prioritario: prioritarioCorto,
			ahora:       fechaFija.Add(3 * time.Minute),
			esperado:    prioritarioCorto,
		},
		{
			nombreCaso:  "General gana en espera larga",
			general:     generalLargo,
			prioritario: prioritarioLargo,
			ahora:       fechaFija.Add(3 * time.Minute),
			esperado:    generalLargo,
		},
		{
			nombreCaso:  "General gana en limite",
			general:     generalLimite,
			prioritario: priotarioLimite,
			ahora:       fechaFija,
			esperado:    generalLimite,
		},
		{
			nombreCaso:  "Retorna general dado que el prioritario es nil",
			general:     generalCorto,
			prioritario: nil,
			ahora:       fechaFija.Add(10 * time.Minute),
			esperado:    generalCorto,
		},
		{
			nombreCaso:  "Retorna prioritario dado que el general es nil",
			general:     nil,
			prioritario: prioritarioCorto,
			ahora:       fechaFija,
			esperado:    prioritarioCorto,
		},
		{
			nombreCaso:  "Retorna nil dado que ambos son nil",
			general:     nil,
			prioritario: nil,
			ahora:       fechaFija,
			esperado:    nil,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombreCaso, func(t *testing.T) {
			got := scheduler(caso.general, caso.prioritario, caso.ahora)
			if got != nil && caso.esperado != nil && got != caso.esperado {
				t.Errorf("esperaba %v, recibi %v", caso.esperado.Prioridad, got.Prioridad)
			} else if got == nil && caso.esperado != nil {
				t.Errorf("se obtuvo un nil inesperado, se espera un paciente %s", caso.esperado.Prioridad)
			} else if got != nil && caso.esperado == nil {
				t.Errorf("se obtuvo un paciente inesperado %s, se espera nil", got.Prioridad)
			} else {
				t.Errorf("se recibieron dos nil de manera inesperada")
			}
		})
	}
}

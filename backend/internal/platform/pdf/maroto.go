package pdf

import (
	"fmt"
	"time"

	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/col"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/props"
)

type ItemReceipt struct {
	Descripcion string
	Cantidad    int
	PrecioUnit  int64
	Subtotal    int64
}

type ReceiptData struct {
	Consecutivo      string
	Fecha            time.Time
	GymNombre        string
	GymNIT           string
	GymDireccion     string
	GymTelefono      string
	ClienteNombres   string
	ClienteApellidos string
	ClienteDocumento string
	ClienteTelefono  string
	MetodoPago       string
	Referencia       *string
	MontoTotal       int64
	CajeroEmail      string
	Estado           string
	MotivoAnulacion  *string
	Items            []ItemReceipt
}

func FormatCOP(val int64) string {
	s := fmt.Sprintf("%d", val)
	n := len(s)
	if n <= 3 {
		return "$ " + s
	}
	var res []byte
	for i, c := range s {
		if i > 0 && (n-i)%3 == 0 {
			res = append(res, '.')
		}
		res = append(res, byte(c))
	}
	return "$ " + string(res)
}

func GenerateReceiptPDF(data ReceiptData) ([]byte, error) {
	cfg := config.NewBuilder().
		WithPageSize("LETTER").
		WithLeftMargin(15).
		WithTopMargin(15).
		WithRightMargin(15).
		Build()

	mrt := maroto.New(cfg)

	// Header: Gym Name & Receipt Title
	mrt.AddRow(20,
		col.New(8).Add(
			text.New(data.GymNombre, props.Text{
				Size:  16,
				Style: fontstyle.Bold,
				Align: align.Left,
			}),
			text.New(fmt.Sprintf("NIT: %s | Dir: %s | Tel: %s", data.GymNIT, data.GymDireccion, data.GymTelefono), props.Text{
				Size:  8,
				Align: align.Left,
			}),
		),
		col.New(4).Add(
			text.New("RECIBO DE PAGO", props.Text{
				Size:  11,
				Style: fontstyle.Bold,
				Align: align.Right,
			}),
			text.New(data.Consecutivo, props.Text{
				Size:  13,
				Style: fontstyle.Bold,
				Color: &props.Color{Red: 30, Green: 64, Blue: 175},
				Align: align.Right,
			}),
		),
	)

	mrt.AddRow(8,
		col.New(12).Add(
			text.New("-----------------------------------------------------------------------------------------------------------------------------------", props.Text{Size: 8, Align: align.Center}),
		),
	)

	// Client & Date Info
	fechaStr := data.Fecha.In(time.FixedZone("America/Bogota", -5*3600)).Format("2006-01-02 15:04:05")
	clienteNombre := "Cliente General / Mostrador"
	if data.ClienteNombres != "" {
		clienteNombre = fmt.Sprintf("%s %s", data.ClienteNombres, data.ClienteApellidos)
	}

	mrt.AddRow(16,
		col.New(6).Add(
			text.New(fmt.Sprintf("Fecha: %s", fechaStr), props.Text{Size: 9}),
			text.New(fmt.Sprintf("Cajero: %s", data.CajeroEmail), props.Text{Size: 9}),
		),
		col.New(6).Add(
			text.New(fmt.Sprintf("Cliente: %s", clienteNombre), props.Text{Size: 9, Style: fontstyle.Bold}),
			text.New(fmt.Sprintf("Doc: %s | Tel: %s", data.ClienteDocumento, data.ClienteTelefono), props.Text{Size: 9}),
		),
	)

	mrt.AddRow(10,
		col.New(12).Add(
			text.New(fmt.Sprintf("Método de Pago: %s", data.MetodoPago), props.Text{Size: 9, Style: fontstyle.Bold}),
		),
	)

	if data.Referencia != nil && *data.Referencia != "" {
		mrt.AddRow(8,
			col.New(12).Add(
				text.New(fmt.Sprintf("Referencia de Transferencia / Comprobante: %s", *data.Referencia), props.Text{Size: 9, Style: fontstyle.Bold, Color: &props.Color{Red: 79, Green: 70, Blue: 229}}),
			),
		)
	}

	if data.Estado == "ANULADO" {
		mrt.AddRow(14,
			col.New(12).Add(
				text.New("¡RECIBO ANULADO!", props.Text{
					Size:  14,
					Style: fontstyle.Bold,
					Color: &props.Color{Red: 220, Green: 38, Blue: 38},
					Align: align.Center,
				}),
				text.New(fmt.Sprintf("Motivo: %s", derefStr(data.MotivoAnulacion)), props.Text{
					Size:  9,
					Color: &props.Color{Red: 220, Green: 38, Blue: 38},
					Align: align.Center,
				}),
			),
		)
	}

	mrt.AddRow(10,
		col.New(12).Add(
			text.New("Detalle de Ítems:", props.Text{Size: 10, Style: fontstyle.Bold}),
		),
	)

	// Items Table Header Row
	mrt.AddRow(8,
		col.New(6).Add(text.New("Descripción", props.Text{Size: 8, Style: fontstyle.Bold})),
		col.New(2).Add(text.New("Cant.", props.Text{Size: 8, Style: fontstyle.Bold, Align: align.Center})),
		col.New(2).Add(text.New("Precio Unit.", props.Text{Size: 8, Style: fontstyle.Bold, Align: align.Right})),
		col.New(2).Add(text.New("Subtotal", props.Text{Size: 8, Style: fontstyle.Bold, Align: align.Right})),
	)

	for _, item := range data.Items {
		mrt.AddRow(8,
			col.New(6).Add(text.New(item.Descripcion, props.Text{Size: 8})),
			col.New(2).Add(text.New(fmt.Sprintf("%d", item.Cantidad), props.Text{Size: 8, Align: align.Center})),
			col.New(2).Add(text.New(FormatCOP(item.PrecioUnit), props.Text{Size: 8, Align: align.Right})),
			col.New(2).Add(text.New(FormatCOP(item.Subtotal), props.Text{Size: 8, Align: align.Right})),
		)
	}

	// Total
	mrt.AddRow(12,
		col.New(8).Add(text.New("", props.Text{})),
		col.New(4).Add(
			text.New(fmt.Sprintf("TOTAL: %s", FormatCOP(data.MontoTotal)), props.Text{
				Size:  11,
				Style: fontstyle.Bold,
				Align: align.Right,
			}),
		),
	)

	mrt.AddRow(15,
		col.New(12).Add(
			text.New("¡Gracias por preferirnos! Conserve este recibo para cualquier reclamo o cambio.", props.Text{
				Size:  8,
				Align: align.Center,
				Color: &props.Color{Red: 107, Green: 114, Blue: 128},
			}),
		),
	)

	document, err := mrt.Generate()
	if err != nil {
		return nil, err
	}
	return document.GetBytes(), nil
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

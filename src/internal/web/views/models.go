package views

type TagModel struct{ ID, Label, Description string }

var TagModels = []TagModel{
	{"produto", "Produto ou equipamento", "Compartilhe dados e acompanhe registros."},
	{"outro", "Objeto pessoal", "Identifique malas, chaves e outros itens."},
	{"pet", "Meu pet", "Facilite o contato com você."},
}

func ModelLabel(id string) string {
	for _, model := range TagModels {
		if model.ID == id {
			return model.Label
		}
	}
	return "Personalizado"
}

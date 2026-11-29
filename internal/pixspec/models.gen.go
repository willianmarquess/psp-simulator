package pixspec

import (
	"encoding/json"
	"fmt"
	"github.com/oapi-codegen/runtime"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"reflect"
	"time"
)

const (
	CobCompletaLocTipoCobCob  CobCompletaLocTipoCob = "cob"
	CobCompletaLocTipoCobCobv CobCompletaLocTipoCob = "cobv"
)

func (e CobCompletaLocTipoCob) Valid() bool {
	switch e {
	case CobCompletaLocTipoCobCob:
		return true
	case CobCompletaLocTipoCobCobv:
		return true
	default:
		return false
	}
}

const (
	CobCompletaValorRetirada0SaqueModalidadeAgenteAGFSS CobCompletaValorRetirada0SaqueModalidadeAgente = "AGFSS"
	CobCompletaValorRetirada0SaqueModalidadeAgenteAGPSS CobCompletaValorRetirada0SaqueModalidadeAgente = "AGPSS"
	CobCompletaValorRetirada0SaqueModalidadeAgenteAGTEC CobCompletaValorRetirada0SaqueModalidadeAgente = "AGTEC"
	CobCompletaValorRetirada0SaqueModalidadeAgenteAGTOT CobCompletaValorRetirada0SaqueModalidadeAgente = "AGTOT"
)

func (e CobCompletaValorRetirada0SaqueModalidadeAgente) Valid() bool {
	switch e {
	case CobCompletaValorRetirada0SaqueModalidadeAgenteAGFSS:
		return true
	case CobCompletaValorRetirada0SaqueModalidadeAgenteAGPSS:
		return true
	case CobCompletaValorRetirada0SaqueModalidadeAgenteAGTEC:
		return true
	case CobCompletaValorRetirada0SaqueModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	CobCompletaValorRetirada1TrocoModalidadeAgenteAGTEC CobCompletaValorRetirada1TrocoModalidadeAgente = "AGTEC"
	CobCompletaValorRetirada1TrocoModalidadeAgenteAGTOT CobCompletaValorRetirada1TrocoModalidadeAgente = "AGTOT"
)

func (e CobCompletaValorRetirada1TrocoModalidadeAgente) Valid() bool {
	switch e {
	case CobCompletaValorRetirada1TrocoModalidadeAgenteAGTEC:
		return true
	case CobCompletaValorRetirada1TrocoModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	CobGeradaLocTipoCobCob  CobGeradaLocTipoCob = "cob"
	CobGeradaLocTipoCobCobv CobGeradaLocTipoCob = "cobv"
)

func (e CobGeradaLocTipoCob) Valid() bool {
	switch e {
	case CobGeradaLocTipoCobCob:
		return true
	case CobGeradaLocTipoCobCobv:
		return true
	default:
		return false
	}
}

const (
	CobGeradaValorRetirada0SaqueModalidadeAgenteAGFSS CobGeradaValorRetirada0SaqueModalidadeAgente = "AGFSS"
	CobGeradaValorRetirada0SaqueModalidadeAgenteAGPSS CobGeradaValorRetirada0SaqueModalidadeAgente = "AGPSS"
	CobGeradaValorRetirada0SaqueModalidadeAgenteAGTEC CobGeradaValorRetirada0SaqueModalidadeAgente = "AGTEC"
	CobGeradaValorRetirada0SaqueModalidadeAgenteAGTOT CobGeradaValorRetirada0SaqueModalidadeAgente = "AGTOT"
)

func (e CobGeradaValorRetirada0SaqueModalidadeAgente) Valid() bool {
	switch e {
	case CobGeradaValorRetirada0SaqueModalidadeAgenteAGFSS:
		return true
	case CobGeradaValorRetirada0SaqueModalidadeAgenteAGPSS:
		return true
	case CobGeradaValorRetirada0SaqueModalidadeAgenteAGTEC:
		return true
	case CobGeradaValorRetirada0SaqueModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	CobGeradaValorRetirada1TrocoModalidadeAgenteAGTEC CobGeradaValorRetirada1TrocoModalidadeAgente = "AGTEC"
	CobGeradaValorRetirada1TrocoModalidadeAgenteAGTOT CobGeradaValorRetirada1TrocoModalidadeAgente = "AGTOT"
)

func (e CobGeradaValorRetirada1TrocoModalidadeAgente) Valid() bool {
	switch e {
	case CobGeradaValorRetirada1TrocoModalidadeAgenteAGTEC:
		return true
	case CobGeradaValorRetirada1TrocoModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	CobPayloadValorRetirada0SaqueModalidadeAgenteAGFSS CobPayloadValorRetirada0SaqueModalidadeAgente = "AGFSS"
	CobPayloadValorRetirada0SaqueModalidadeAgenteAGPSS CobPayloadValorRetirada0SaqueModalidadeAgente = "AGPSS"
	CobPayloadValorRetirada0SaqueModalidadeAgenteAGTEC CobPayloadValorRetirada0SaqueModalidadeAgente = "AGTEC"
	CobPayloadValorRetirada0SaqueModalidadeAgenteAGTOT CobPayloadValorRetirada0SaqueModalidadeAgente = "AGTOT"
)

func (e CobPayloadValorRetirada0SaqueModalidadeAgente) Valid() bool {
	switch e {
	case CobPayloadValorRetirada0SaqueModalidadeAgenteAGFSS:
		return true
	case CobPayloadValorRetirada0SaqueModalidadeAgenteAGPSS:
		return true
	case CobPayloadValorRetirada0SaqueModalidadeAgenteAGTEC:
		return true
	case CobPayloadValorRetirada0SaqueModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	CobPayloadValorRetirada1TrocoModalidadeAgenteAGTEC CobPayloadValorRetirada1TrocoModalidadeAgente = "AGTEC"
	CobPayloadValorRetirada1TrocoModalidadeAgenteAGTOT CobPayloadValorRetirada1TrocoModalidadeAgente = "AGTOT"
)

func (e CobPayloadValorRetirada1TrocoModalidadeAgente) Valid() bool {
	switch e {
	case CobPayloadValorRetirada1TrocoModalidadeAgenteAGTEC:
		return true
	case CobPayloadValorRetirada1TrocoModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	CobRAtualizacaoAtualizacaoStatusATIVA     CobRAtualizacaoAtualizacaoStatus = "ATIVA"
	CobRAtualizacaoAtualizacaoStatusCANCELADA CobRAtualizacaoAtualizacaoStatus = "CANCELADA"
	CobRAtualizacaoAtualizacaoStatusCONCLUIDA CobRAtualizacaoAtualizacaoStatus = "CONCLUIDA"
	CobRAtualizacaoAtualizacaoStatusCRIADA    CobRAtualizacaoAtualizacaoStatus = "CRIADA"
	CobRAtualizacaoAtualizacaoStatusEXPIRADA  CobRAtualizacaoAtualizacaoStatus = "EXPIRADA"
	CobRAtualizacaoAtualizacaoStatusREJEITADA CobRAtualizacaoAtualizacaoStatus = "REJEITADA"
)

func (e CobRAtualizacaoAtualizacaoStatus) Valid() bool {
	switch e {
	case CobRAtualizacaoAtualizacaoStatusATIVA:
		return true
	case CobRAtualizacaoAtualizacaoStatusCANCELADA:
		return true
	case CobRAtualizacaoAtualizacaoStatusCONCLUIDA:
		return true
	case CobRAtualizacaoAtualizacaoStatusCRIADA:
		return true
	case CobRAtualizacaoAtualizacaoStatusEXPIRADA:
		return true
	case CobRAtualizacaoAtualizacaoStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	CobRAtualizacaoEncerramento0CancelamentoCodigoACCT CobRAtualizacaoEncerramento0CancelamentoCodigo = "ACCT"
	CobRAtualizacaoEncerramento0CancelamentoCodigoBLCK CobRAtualizacaoEncerramento0CancelamentoCodigo = "BLCK"
	CobRAtualizacaoEncerramento0CancelamentoCodigoCCLD CobRAtualizacaoEncerramento0CancelamentoCodigo = "CCLD"
	CobRAtualizacaoEncerramento0CancelamentoCodigoFAIL CobRAtualizacaoEncerramento0CancelamentoCodigo = "FAIL"
	CobRAtualizacaoEncerramento0CancelamentoCodigoOTHR CobRAtualizacaoEncerramento0CancelamentoCodigo = "OTHR"
	CobRAtualizacaoEncerramento0CancelamentoCodigoSLBD CobRAtualizacaoEncerramento0CancelamentoCodigo = "SLBD"
	CobRAtualizacaoEncerramento0CancelamentoCodigoSLCR CobRAtualizacaoEncerramento0CancelamentoCodigo = "SLCR"
)

func (e CobRAtualizacaoEncerramento0CancelamentoCodigo) Valid() bool {
	switch e {
	case CobRAtualizacaoEncerramento0CancelamentoCodigoACCT:
		return true
	case CobRAtualizacaoEncerramento0CancelamentoCodigoBLCK:
		return true
	case CobRAtualizacaoEncerramento0CancelamentoCodigoCCLD:
		return true
	case CobRAtualizacaoEncerramento0CancelamentoCodigoFAIL:
		return true
	case CobRAtualizacaoEncerramento0CancelamentoCodigoOTHR:
		return true
	case CobRAtualizacaoEncerramento0CancelamentoCodigoSLBD:
		return true
	case CobRAtualizacaoEncerramento0CancelamentoCodigoSLCR:
		return true
	default:
		return false
	}
}

const (
	CobRAtualizacaoEncerramento0CancelamentoSolicitantePSPPAGADOR       CobRAtualizacaoEncerramento0CancelamentoSolicitante = "PSP_PAGADOR"
	CobRAtualizacaoEncerramento0CancelamentoSolicitantePSPRECEBEDOR     CobRAtualizacaoEncerramento0CancelamentoSolicitante = "PSP_RECEBEDOR"
	CobRAtualizacaoEncerramento0CancelamentoSolicitanteUSUARIOPAGADOR   CobRAtualizacaoEncerramento0CancelamentoSolicitante = "USUARIO_PAGADOR"
	CobRAtualizacaoEncerramento0CancelamentoSolicitanteUSUARIORECEBEDOR CobRAtualizacaoEncerramento0CancelamentoSolicitante = "USUARIO_RECEBEDOR"
)

func (e CobRAtualizacaoEncerramento0CancelamentoSolicitante) Valid() bool {
	switch e {
	case CobRAtualizacaoEncerramento0CancelamentoSolicitantePSPPAGADOR:
		return true
	case CobRAtualizacaoEncerramento0CancelamentoSolicitantePSPRECEBEDOR:
		return true
	case CobRAtualizacaoEncerramento0CancelamentoSolicitanteUSUARIOPAGADOR:
		return true
	case CobRAtualizacaoEncerramento0CancelamentoSolicitanteUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	CobRAtualizacaoEncerramento1RejeicaoCodigoAB10 CobRAtualizacaoEncerramento1RejeicaoCodigo = "AB10"
	CobRAtualizacaoEncerramento1RejeicaoCodigoAC05 CobRAtualizacaoEncerramento1RejeicaoCodigo = "AC05"
	CobRAtualizacaoEncerramento1RejeicaoCodigoAC06 CobRAtualizacaoEncerramento1RejeicaoCodigo = "AC06"
	CobRAtualizacaoEncerramento1RejeicaoCodigoAM02 CobRAtualizacaoEncerramento1RejeicaoCodigo = "AM02"
	CobRAtualizacaoEncerramento1RejeicaoCodigoAM09 CobRAtualizacaoEncerramento1RejeicaoCodigo = "AM09"
	CobRAtualizacaoEncerramento1RejeicaoCodigoDENC CobRAtualizacaoEncerramento1RejeicaoCodigo = "DENC"
	CobRAtualizacaoEncerramento1RejeicaoCodigoDS27 CobRAtualizacaoEncerramento1RejeicaoCodigo = "DS27"
	CobRAtualizacaoEncerramento1RejeicaoCodigoDTED CobRAtualizacaoEncerramento1RejeicaoCodigo = "DTED"
	CobRAtualizacaoEncerramento1RejeicaoCodigoDTNT CobRAtualizacaoEncerramento1RejeicaoCodigo = "DTNT"
	CobRAtualizacaoEncerramento1RejeicaoCodigoFBRD CobRAtualizacaoEncerramento1RejeicaoCodigo = "FBRD"
	CobRAtualizacaoEncerramento1RejeicaoCodigoIRNT CobRAtualizacaoEncerramento1RejeicaoCodigo = "IRNT"
	CobRAtualizacaoEncerramento1RejeicaoCodigoMIDI CobRAtualizacaoEncerramento1RejeicaoCodigo = "MIDI"
	CobRAtualizacaoEncerramento1RejeicaoCodigoMSUC CobRAtualizacaoEncerramento1RejeicaoCodigo = "MSUC"
	CobRAtualizacaoEncerramento1RejeicaoCodigoNIEC CobRAtualizacaoEncerramento1RejeicaoCodigo = "NIEC"
	CobRAtualizacaoEncerramento1RejeicaoCodigoNIPA CobRAtualizacaoEncerramento1RejeicaoCodigo = "NIPA"
	CobRAtualizacaoEncerramento1RejeicaoCodigoNITX CobRAtualizacaoEncerramento1RejeicaoCodigo = "NITX"
	CobRAtualizacaoEncerramento1RejeicaoCodigoQUNT CobRAtualizacaoEncerramento1RejeicaoCodigo = "QUNT"
	CobRAtualizacaoEncerramento1RejeicaoCodigoRC09 CobRAtualizacaoEncerramento1RejeicaoCodigo = "RC09"
	CobRAtualizacaoEncerramento1RejeicaoCodigoUDEI CobRAtualizacaoEncerramento1RejeicaoCodigo = "UDEI"
)

func (e CobRAtualizacaoEncerramento1RejeicaoCodigo) Valid() bool {
	switch e {
	case CobRAtualizacaoEncerramento1RejeicaoCodigoAB10:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoAC05:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoAC06:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoAM02:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoAM09:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoDENC:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoDS27:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoDTED:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoDTNT:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoFBRD:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoIRNT:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoMIDI:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoMSUC:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoNIEC:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoNIPA:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoNITX:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoQUNT:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoRC09:
		return true
	case CobRAtualizacaoEncerramento1RejeicaoCodigoUDEI:
		return true
	default:
		return false
	}
}

const (
	CobRCompletaAtualizacaoStatusATIVA     CobRCompletaAtualizacaoStatus = "ATIVA"
	CobRCompletaAtualizacaoStatusCANCELADA CobRCompletaAtualizacaoStatus = "CANCELADA"
	CobRCompletaAtualizacaoStatusCONCLUIDA CobRCompletaAtualizacaoStatus = "CONCLUIDA"
	CobRCompletaAtualizacaoStatusCRIADA    CobRCompletaAtualizacaoStatus = "CRIADA"
	CobRCompletaAtualizacaoStatusEXPIRADA  CobRCompletaAtualizacaoStatus = "EXPIRADA"
	CobRCompletaAtualizacaoStatusREJEITADA CobRCompletaAtualizacaoStatus = "REJEITADA"
)

func (e CobRCompletaAtualizacaoStatus) Valid() bool {
	switch e {
	case CobRCompletaAtualizacaoStatusATIVA:
		return true
	case CobRCompletaAtualizacaoStatusCANCELADA:
		return true
	case CobRCompletaAtualizacaoStatusCONCLUIDA:
		return true
	case CobRCompletaAtualizacaoStatusCRIADA:
		return true
	case CobRCompletaAtualizacaoStatusEXPIRADA:
		return true
	case CobRCompletaAtualizacaoStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	CobRCompletaEncerramento0CancelamentoCodigoACCT CobRCompletaEncerramento0CancelamentoCodigo = "ACCT"
	CobRCompletaEncerramento0CancelamentoCodigoBLCK CobRCompletaEncerramento0CancelamentoCodigo = "BLCK"
	CobRCompletaEncerramento0CancelamentoCodigoCCLD CobRCompletaEncerramento0CancelamentoCodigo = "CCLD"
	CobRCompletaEncerramento0CancelamentoCodigoFAIL CobRCompletaEncerramento0CancelamentoCodigo = "FAIL"
	CobRCompletaEncerramento0CancelamentoCodigoOTHR CobRCompletaEncerramento0CancelamentoCodigo = "OTHR"
	CobRCompletaEncerramento0CancelamentoCodigoSLBD CobRCompletaEncerramento0CancelamentoCodigo = "SLBD"
	CobRCompletaEncerramento0CancelamentoCodigoSLCR CobRCompletaEncerramento0CancelamentoCodigo = "SLCR"
)

func (e CobRCompletaEncerramento0CancelamentoCodigo) Valid() bool {
	switch e {
	case CobRCompletaEncerramento0CancelamentoCodigoACCT:
		return true
	case CobRCompletaEncerramento0CancelamentoCodigoBLCK:
		return true
	case CobRCompletaEncerramento0CancelamentoCodigoCCLD:
		return true
	case CobRCompletaEncerramento0CancelamentoCodigoFAIL:
		return true
	case CobRCompletaEncerramento0CancelamentoCodigoOTHR:
		return true
	case CobRCompletaEncerramento0CancelamentoCodigoSLBD:
		return true
	case CobRCompletaEncerramento0CancelamentoCodigoSLCR:
		return true
	default:
		return false
	}
}

const (
	CobRCompletaEncerramento0CancelamentoSolicitantePSPPAGADOR       CobRCompletaEncerramento0CancelamentoSolicitante = "PSP_PAGADOR"
	CobRCompletaEncerramento0CancelamentoSolicitantePSPRECEBEDOR     CobRCompletaEncerramento0CancelamentoSolicitante = "PSP_RECEBEDOR"
	CobRCompletaEncerramento0CancelamentoSolicitanteUSUARIOPAGADOR   CobRCompletaEncerramento0CancelamentoSolicitante = "USUARIO_PAGADOR"
	CobRCompletaEncerramento0CancelamentoSolicitanteUSUARIORECEBEDOR CobRCompletaEncerramento0CancelamentoSolicitante = "USUARIO_RECEBEDOR"
)

func (e CobRCompletaEncerramento0CancelamentoSolicitante) Valid() bool {
	switch e {
	case CobRCompletaEncerramento0CancelamentoSolicitantePSPPAGADOR:
		return true
	case CobRCompletaEncerramento0CancelamentoSolicitantePSPRECEBEDOR:
		return true
	case CobRCompletaEncerramento0CancelamentoSolicitanteUSUARIOPAGADOR:
		return true
	case CobRCompletaEncerramento0CancelamentoSolicitanteUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	CobRCompletaEncerramento1RejeicaoCodigoAB10 CobRCompletaEncerramento1RejeicaoCodigo = "AB10"
	CobRCompletaEncerramento1RejeicaoCodigoAC05 CobRCompletaEncerramento1RejeicaoCodigo = "AC05"
	CobRCompletaEncerramento1RejeicaoCodigoAC06 CobRCompletaEncerramento1RejeicaoCodigo = "AC06"
	CobRCompletaEncerramento1RejeicaoCodigoAM02 CobRCompletaEncerramento1RejeicaoCodigo = "AM02"
	CobRCompletaEncerramento1RejeicaoCodigoAM09 CobRCompletaEncerramento1RejeicaoCodigo = "AM09"
	CobRCompletaEncerramento1RejeicaoCodigoDENC CobRCompletaEncerramento1RejeicaoCodigo = "DENC"
	CobRCompletaEncerramento1RejeicaoCodigoDS27 CobRCompletaEncerramento1RejeicaoCodigo = "DS27"
	CobRCompletaEncerramento1RejeicaoCodigoDTED CobRCompletaEncerramento1RejeicaoCodigo = "DTED"
	CobRCompletaEncerramento1RejeicaoCodigoDTNT CobRCompletaEncerramento1RejeicaoCodigo = "DTNT"
	CobRCompletaEncerramento1RejeicaoCodigoFBRD CobRCompletaEncerramento1RejeicaoCodigo = "FBRD"
	CobRCompletaEncerramento1RejeicaoCodigoIRNT CobRCompletaEncerramento1RejeicaoCodigo = "IRNT"
	CobRCompletaEncerramento1RejeicaoCodigoMIDI CobRCompletaEncerramento1RejeicaoCodigo = "MIDI"
	CobRCompletaEncerramento1RejeicaoCodigoMSUC CobRCompletaEncerramento1RejeicaoCodigo = "MSUC"
	CobRCompletaEncerramento1RejeicaoCodigoNIEC CobRCompletaEncerramento1RejeicaoCodigo = "NIEC"
	CobRCompletaEncerramento1RejeicaoCodigoNIPA CobRCompletaEncerramento1RejeicaoCodigo = "NIPA"
	CobRCompletaEncerramento1RejeicaoCodigoNITX CobRCompletaEncerramento1RejeicaoCodigo = "NITX"
	CobRCompletaEncerramento1RejeicaoCodigoQUNT CobRCompletaEncerramento1RejeicaoCodigo = "QUNT"
	CobRCompletaEncerramento1RejeicaoCodigoRC09 CobRCompletaEncerramento1RejeicaoCodigo = "RC09"
	CobRCompletaEncerramento1RejeicaoCodigoUDEI CobRCompletaEncerramento1RejeicaoCodigo = "UDEI"
)

func (e CobRCompletaEncerramento1RejeicaoCodigo) Valid() bool {
	switch e {
	case CobRCompletaEncerramento1RejeicaoCodigoAB10:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoAC05:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoAC06:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoAM02:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoAM09:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoDENC:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoDS27:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoDTED:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoDTNT:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoFBRD:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoIRNT:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoMIDI:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoMSUC:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoNIEC:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoNIPA:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoNITX:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoQUNT:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoRC09:
		return true
	case CobRCompletaEncerramento1RejeicaoCodigoUDEI:
		return true
	default:
		return false
	}
}

const (
	CobRCompletaPoliticaRetentativaNAOPERMITE  CobRCompletaPoliticaRetentativa = "NAO_PERMITE"
	CobRCompletaPoliticaRetentativaPERMITE3R7D CobRCompletaPoliticaRetentativa = "PERMITE_3R_7D"
)

func (e CobRCompletaPoliticaRetentativa) Valid() bool {
	switch e {
	case CobRCompletaPoliticaRetentativaNAOPERMITE:
		return true
	case CobRCompletaPoliticaRetentativaPERMITE3R7D:
		return true
	default:
		return false
	}
}

const (
	CobRCompletaStatusATIVA     CobRCompletaStatus = "ATIVA"
	CobRCompletaStatusCANCELADA CobRCompletaStatus = "CANCELADA"
	CobRCompletaStatusCONCLUIDA CobRCompletaStatus = "CONCLUIDA"
	CobRCompletaStatusCRIADA    CobRCompletaStatus = "CRIADA"
	CobRCompletaStatusEXPIRADA  CobRCompletaStatus = "EXPIRADA"
	CobRCompletaStatusREJEITADA CobRCompletaStatus = "REJEITADA"
)

func (e CobRCompletaStatus) Valid() bool {
	switch e {
	case CobRCompletaStatusATIVA:
		return true
	case CobRCompletaStatusCANCELADA:
		return true
	case CobRCompletaStatusCONCLUIDA:
		return true
	case CobRCompletaStatusCRIADA:
		return true
	case CobRCompletaStatusEXPIRADA:
		return true
	case CobRCompletaStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	CobRCompletaTentativasAtualizacaoStatusAGENDADA   CobRCompletaTentativasAtualizacaoStatus = "AGENDADA"
	CobRCompletaTentativasAtualizacaoStatusCANCELADA  CobRCompletaTentativasAtualizacaoStatus = "CANCELADA"
	CobRCompletaTentativasAtualizacaoStatusEXPIRADA   CobRCompletaTentativasAtualizacaoStatus = "EXPIRADA"
	CobRCompletaTentativasAtualizacaoStatusPAGA       CobRCompletaTentativasAtualizacaoStatus = "PAGA"
	CobRCompletaTentativasAtualizacaoStatusREJEITADA  CobRCompletaTentativasAtualizacaoStatus = "REJEITADA"
	CobRCompletaTentativasAtualizacaoStatusSOLICITADA CobRCompletaTentativasAtualizacaoStatus = "SOLICITADA"
)

func (e CobRCompletaTentativasAtualizacaoStatus) Valid() bool {
	switch e {
	case CobRCompletaTentativasAtualizacaoStatusAGENDADA:
		return true
	case CobRCompletaTentativasAtualizacaoStatusCANCELADA:
		return true
	case CobRCompletaTentativasAtualizacaoStatusEXPIRADA:
		return true
	case CobRCompletaTentativasAtualizacaoStatusPAGA:
		return true
	case CobRCompletaTentativasAtualizacaoStatusREJEITADA:
		return true
	case CobRCompletaTentativasAtualizacaoStatusSOLICITADA:
		return true
	default:
		return false
	}
}

const (
	CobRCompletaTentativasRejeicaoCodigoAB10 CobRCompletaTentativasRejeicaoCodigo = "AB10"
	CobRCompletaTentativasRejeicaoCodigoAC05 CobRCompletaTentativasRejeicaoCodigo = "AC05"
	CobRCompletaTentativasRejeicaoCodigoAC06 CobRCompletaTentativasRejeicaoCodigo = "AC06"
	CobRCompletaTentativasRejeicaoCodigoAM02 CobRCompletaTentativasRejeicaoCodigo = "AM02"
	CobRCompletaTentativasRejeicaoCodigoAM09 CobRCompletaTentativasRejeicaoCodigo = "AM09"
	CobRCompletaTentativasRejeicaoCodigoDENC CobRCompletaTentativasRejeicaoCodigo = "DENC"
	CobRCompletaTentativasRejeicaoCodigoDS27 CobRCompletaTentativasRejeicaoCodigo = "DS27"
	CobRCompletaTentativasRejeicaoCodigoDTED CobRCompletaTentativasRejeicaoCodigo = "DTED"
	CobRCompletaTentativasRejeicaoCodigoDTNT CobRCompletaTentativasRejeicaoCodigo = "DTNT"
	CobRCompletaTentativasRejeicaoCodigoFBRD CobRCompletaTentativasRejeicaoCodigo = "FBRD"
	CobRCompletaTentativasRejeicaoCodigoIRNT CobRCompletaTentativasRejeicaoCodigo = "IRNT"
	CobRCompletaTentativasRejeicaoCodigoMIDI CobRCompletaTentativasRejeicaoCodigo = "MIDI"
	CobRCompletaTentativasRejeicaoCodigoMSUC CobRCompletaTentativasRejeicaoCodigo = "MSUC"
	CobRCompletaTentativasRejeicaoCodigoNIEC CobRCompletaTentativasRejeicaoCodigo = "NIEC"
	CobRCompletaTentativasRejeicaoCodigoNIPA CobRCompletaTentativasRejeicaoCodigo = "NIPA"
	CobRCompletaTentativasRejeicaoCodigoNITX CobRCompletaTentativasRejeicaoCodigo = "NITX"
	CobRCompletaTentativasRejeicaoCodigoQUNT CobRCompletaTentativasRejeicaoCodigo = "QUNT"
	CobRCompletaTentativasRejeicaoCodigoRC09 CobRCompletaTentativasRejeicaoCodigo = "RC09"
	CobRCompletaTentativasRejeicaoCodigoUDEI CobRCompletaTentativasRejeicaoCodigo = "UDEI"
)

func (e CobRCompletaTentativasRejeicaoCodigo) Valid() bool {
	switch e {
	case CobRCompletaTentativasRejeicaoCodigoAB10:
		return true
	case CobRCompletaTentativasRejeicaoCodigoAC05:
		return true
	case CobRCompletaTentativasRejeicaoCodigoAC06:
		return true
	case CobRCompletaTentativasRejeicaoCodigoAM02:
		return true
	case CobRCompletaTentativasRejeicaoCodigoAM09:
		return true
	case CobRCompletaTentativasRejeicaoCodigoDENC:
		return true
	case CobRCompletaTentativasRejeicaoCodigoDS27:
		return true
	case CobRCompletaTentativasRejeicaoCodigoDTED:
		return true
	case CobRCompletaTentativasRejeicaoCodigoDTNT:
		return true
	case CobRCompletaTentativasRejeicaoCodigoFBRD:
		return true
	case CobRCompletaTentativasRejeicaoCodigoIRNT:
		return true
	case CobRCompletaTentativasRejeicaoCodigoMIDI:
		return true
	case CobRCompletaTentativasRejeicaoCodigoMSUC:
		return true
	case CobRCompletaTentativasRejeicaoCodigoNIEC:
		return true
	case CobRCompletaTentativasRejeicaoCodigoNIPA:
		return true
	case CobRCompletaTentativasRejeicaoCodigoNITX:
		return true
	case CobRCompletaTentativasRejeicaoCodigoQUNT:
		return true
	case CobRCompletaTentativasRejeicaoCodigoRC09:
		return true
	case CobRCompletaTentativasRejeicaoCodigoUDEI:
		return true
	default:
		return false
	}
}

const (
	CobRCompletaTentativasStatusAGENDADA   CobRCompletaTentativasStatus = "AGENDADA"
	CobRCompletaTentativasStatusCANCELADA  CobRCompletaTentativasStatus = "CANCELADA"
	CobRCompletaTentativasStatusEXPIRADA   CobRCompletaTentativasStatus = "EXPIRADA"
	CobRCompletaTentativasStatusPAGA       CobRCompletaTentativasStatus = "PAGA"
	CobRCompletaTentativasStatusREJEITADA  CobRCompletaTentativasStatus = "REJEITADA"
	CobRCompletaTentativasStatusSOLICITADA CobRCompletaTentativasStatus = "SOLICITADA"
)

func (e CobRCompletaTentativasStatus) Valid() bool {
	switch e {
	case CobRCompletaTentativasStatusAGENDADA:
		return true
	case CobRCompletaTentativasStatusCANCELADA:
		return true
	case CobRCompletaTentativasStatusEXPIRADA:
		return true
	case CobRCompletaTentativasStatusPAGA:
		return true
	case CobRCompletaTentativasStatusREJEITADA:
		return true
	case CobRCompletaTentativasStatusSOLICITADA:
		return true
	default:
		return false
	}
}

const (
	CobRCompletaTentativasTipoAGND CobRCompletaTentativasTipo = "AGND"
	CobRCompletaTentativasTipoNTAG CobRCompletaTentativasTipo = "NTAG"
	CobRCompletaTentativasTipoRIFL CobRCompletaTentativasTipo = "RIFL"
)

func (e CobRCompletaTentativasTipo) Valid() bool {
	switch e {
	case CobRCompletaTentativasTipoAGND:
		return true
	case CobRCompletaTentativasTipoNTAG:
		return true
	case CobRCompletaTentativasTipoRIFL:
		return true
	default:
		return false
	}
}

const (
	CobRConfiguracaoPoliticaRetentativaNAOPERMITE  CobRConfiguracaoPoliticaRetentativa = "NAO_PERMITE"
	CobRConfiguracaoPoliticaRetentativaPERMITE3R7D CobRConfiguracaoPoliticaRetentativa = "PERMITE_3R_7D"
)

func (e CobRConfiguracaoPoliticaRetentativa) Valid() bool {
	switch e {
	case CobRConfiguracaoPoliticaRetentativaNAOPERMITE:
		return true
	case CobRConfiguracaoPoliticaRetentativaPERMITE3R7D:
		return true
	default:
		return false
	}
}

const (
	CobRGeradaStatusATIVA     CobRGeradaStatus = "ATIVA"
	CobRGeradaStatusCANCELADA CobRGeradaStatus = "CANCELADA"
	CobRGeradaStatusCONCLUIDA CobRGeradaStatus = "CONCLUIDA"
	CobRGeradaStatusCRIADA    CobRGeradaStatus = "CRIADA"
	CobRGeradaStatusEXPIRADA  CobRGeradaStatus = "EXPIRADA"
	CobRGeradaStatusREJEITADA CobRGeradaStatus = "REJEITADA"
)

func (e CobRGeradaStatus) Valid() bool {
	switch e {
	case CobRGeradaStatusATIVA:
		return true
	case CobRGeradaStatusCANCELADA:
		return true
	case CobRGeradaStatusCONCLUIDA:
		return true
	case CobRGeradaStatusCRIADA:
		return true
	case CobRGeradaStatusEXPIRADA:
		return true
	case CobRGeradaStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	CobRNotificationAtualizacaoStatusATIVA     CobRNotificationAtualizacaoStatus = "ATIVA"
	CobRNotificationAtualizacaoStatusCANCELADA CobRNotificationAtualizacaoStatus = "CANCELADA"
	CobRNotificationAtualizacaoStatusCONCLUIDA CobRNotificationAtualizacaoStatus = "CONCLUIDA"
	CobRNotificationAtualizacaoStatusCRIADA    CobRNotificationAtualizacaoStatus = "CRIADA"
	CobRNotificationAtualizacaoStatusEXPIRADA  CobRNotificationAtualizacaoStatus = "EXPIRADA"
	CobRNotificationAtualizacaoStatusREJEITADA CobRNotificationAtualizacaoStatus = "REJEITADA"
)

func (e CobRNotificationAtualizacaoStatus) Valid() bool {
	switch e {
	case CobRNotificationAtualizacaoStatusATIVA:
		return true
	case CobRNotificationAtualizacaoStatusCANCELADA:
		return true
	case CobRNotificationAtualizacaoStatusCONCLUIDA:
		return true
	case CobRNotificationAtualizacaoStatusCRIADA:
		return true
	case CobRNotificationAtualizacaoStatusEXPIRADA:
		return true
	case CobRNotificationAtualizacaoStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	CobRNotificationEncerramento0CancelamentoCodigoACCT CobRNotificationEncerramento0CancelamentoCodigo = "ACCT"
	CobRNotificationEncerramento0CancelamentoCodigoBLCK CobRNotificationEncerramento0CancelamentoCodigo = "BLCK"
	CobRNotificationEncerramento0CancelamentoCodigoCCLD CobRNotificationEncerramento0CancelamentoCodigo = "CCLD"
	CobRNotificationEncerramento0CancelamentoCodigoFAIL CobRNotificationEncerramento0CancelamentoCodigo = "FAIL"
	CobRNotificationEncerramento0CancelamentoCodigoOTHR CobRNotificationEncerramento0CancelamentoCodigo = "OTHR"
	CobRNotificationEncerramento0CancelamentoCodigoSLBD CobRNotificationEncerramento0CancelamentoCodigo = "SLBD"
	CobRNotificationEncerramento0CancelamentoCodigoSLCR CobRNotificationEncerramento0CancelamentoCodigo = "SLCR"
)

func (e CobRNotificationEncerramento0CancelamentoCodigo) Valid() bool {
	switch e {
	case CobRNotificationEncerramento0CancelamentoCodigoACCT:
		return true
	case CobRNotificationEncerramento0CancelamentoCodigoBLCK:
		return true
	case CobRNotificationEncerramento0CancelamentoCodigoCCLD:
		return true
	case CobRNotificationEncerramento0CancelamentoCodigoFAIL:
		return true
	case CobRNotificationEncerramento0CancelamentoCodigoOTHR:
		return true
	case CobRNotificationEncerramento0CancelamentoCodigoSLBD:
		return true
	case CobRNotificationEncerramento0CancelamentoCodigoSLCR:
		return true
	default:
		return false
	}
}

const (
	CobRNotificationEncerramento0CancelamentoSolicitantePSPPAGADOR       CobRNotificationEncerramento0CancelamentoSolicitante = "PSP_PAGADOR"
	CobRNotificationEncerramento0CancelamentoSolicitantePSPRECEBEDOR     CobRNotificationEncerramento0CancelamentoSolicitante = "PSP_RECEBEDOR"
	CobRNotificationEncerramento0CancelamentoSolicitanteUSUARIOPAGADOR   CobRNotificationEncerramento0CancelamentoSolicitante = "USUARIO_PAGADOR"
	CobRNotificationEncerramento0CancelamentoSolicitanteUSUARIORECEBEDOR CobRNotificationEncerramento0CancelamentoSolicitante = "USUARIO_RECEBEDOR"
)

func (e CobRNotificationEncerramento0CancelamentoSolicitante) Valid() bool {
	switch e {
	case CobRNotificationEncerramento0CancelamentoSolicitantePSPPAGADOR:
		return true
	case CobRNotificationEncerramento0CancelamentoSolicitantePSPRECEBEDOR:
		return true
	case CobRNotificationEncerramento0CancelamentoSolicitanteUSUARIOPAGADOR:
		return true
	case CobRNotificationEncerramento0CancelamentoSolicitanteUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	CobRNotificationEncerramento1RejeicaoCodigoAB10 CobRNotificationEncerramento1RejeicaoCodigo = "AB10"
	CobRNotificationEncerramento1RejeicaoCodigoAC05 CobRNotificationEncerramento1RejeicaoCodigo = "AC05"
	CobRNotificationEncerramento1RejeicaoCodigoAC06 CobRNotificationEncerramento1RejeicaoCodigo = "AC06"
	CobRNotificationEncerramento1RejeicaoCodigoAM02 CobRNotificationEncerramento1RejeicaoCodigo = "AM02"
	CobRNotificationEncerramento1RejeicaoCodigoAM09 CobRNotificationEncerramento1RejeicaoCodigo = "AM09"
	CobRNotificationEncerramento1RejeicaoCodigoDENC CobRNotificationEncerramento1RejeicaoCodigo = "DENC"
	CobRNotificationEncerramento1RejeicaoCodigoDS27 CobRNotificationEncerramento1RejeicaoCodigo = "DS27"
	CobRNotificationEncerramento1RejeicaoCodigoDTED CobRNotificationEncerramento1RejeicaoCodigo = "DTED"
	CobRNotificationEncerramento1RejeicaoCodigoDTNT CobRNotificationEncerramento1RejeicaoCodigo = "DTNT"
	CobRNotificationEncerramento1RejeicaoCodigoFBRD CobRNotificationEncerramento1RejeicaoCodigo = "FBRD"
	CobRNotificationEncerramento1RejeicaoCodigoIRNT CobRNotificationEncerramento1RejeicaoCodigo = "IRNT"
	CobRNotificationEncerramento1RejeicaoCodigoMIDI CobRNotificationEncerramento1RejeicaoCodigo = "MIDI"
	CobRNotificationEncerramento1RejeicaoCodigoMSUC CobRNotificationEncerramento1RejeicaoCodigo = "MSUC"
	CobRNotificationEncerramento1RejeicaoCodigoNIEC CobRNotificationEncerramento1RejeicaoCodigo = "NIEC"
	CobRNotificationEncerramento1RejeicaoCodigoNIPA CobRNotificationEncerramento1RejeicaoCodigo = "NIPA"
	CobRNotificationEncerramento1RejeicaoCodigoNITX CobRNotificationEncerramento1RejeicaoCodigo = "NITX"
	CobRNotificationEncerramento1RejeicaoCodigoQUNT CobRNotificationEncerramento1RejeicaoCodigo = "QUNT"
	CobRNotificationEncerramento1RejeicaoCodigoRC09 CobRNotificationEncerramento1RejeicaoCodigo = "RC09"
	CobRNotificationEncerramento1RejeicaoCodigoUDEI CobRNotificationEncerramento1RejeicaoCodigo = "UDEI"
)

func (e CobRNotificationEncerramento1RejeicaoCodigo) Valid() bool {
	switch e {
	case CobRNotificationEncerramento1RejeicaoCodigoAB10:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoAC05:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoAC06:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoAM02:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoAM09:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoDENC:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoDS27:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoDTED:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoDTNT:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoFBRD:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoIRNT:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoMIDI:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoMSUC:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoNIEC:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoNIPA:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoNITX:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoQUNT:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoRC09:
		return true
	case CobRNotificationEncerramento1RejeicaoCodigoUDEI:
		return true
	default:
		return false
	}
}

const (
	CobRNotificationStatusATIVA     CobRNotificationStatus = "ATIVA"
	CobRNotificationStatusCANCELADA CobRNotificationStatus = "CANCELADA"
	CobRNotificationStatusCONCLUIDA CobRNotificationStatus = "CONCLUIDA"
	CobRNotificationStatusCRIADA    CobRNotificationStatus = "CRIADA"
	CobRNotificationStatusEXPIRADA  CobRNotificationStatus = "EXPIRADA"
	CobRNotificationStatusREJEITADA CobRNotificationStatus = "REJEITADA"
)

func (e CobRNotificationStatus) Valid() bool {
	switch e {
	case CobRNotificationStatusATIVA:
		return true
	case CobRNotificationStatusCANCELADA:
		return true
	case CobRNotificationStatusCONCLUIDA:
		return true
	case CobRNotificationStatusCRIADA:
		return true
	case CobRNotificationStatusEXPIRADA:
		return true
	case CobRNotificationStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	CobRNotificationTentativasAtualizacaoStatusAGENDADA   CobRNotificationTentativasAtualizacaoStatus = "AGENDADA"
	CobRNotificationTentativasAtualizacaoStatusCANCELADA  CobRNotificationTentativasAtualizacaoStatus = "CANCELADA"
	CobRNotificationTentativasAtualizacaoStatusEXPIRADA   CobRNotificationTentativasAtualizacaoStatus = "EXPIRADA"
	CobRNotificationTentativasAtualizacaoStatusPAGA       CobRNotificationTentativasAtualizacaoStatus = "PAGA"
	CobRNotificationTentativasAtualizacaoStatusREJEITADA  CobRNotificationTentativasAtualizacaoStatus = "REJEITADA"
	CobRNotificationTentativasAtualizacaoStatusSOLICITADA CobRNotificationTentativasAtualizacaoStatus = "SOLICITADA"
)

func (e CobRNotificationTentativasAtualizacaoStatus) Valid() bool {
	switch e {
	case CobRNotificationTentativasAtualizacaoStatusAGENDADA:
		return true
	case CobRNotificationTentativasAtualizacaoStatusCANCELADA:
		return true
	case CobRNotificationTentativasAtualizacaoStatusEXPIRADA:
		return true
	case CobRNotificationTentativasAtualizacaoStatusPAGA:
		return true
	case CobRNotificationTentativasAtualizacaoStatusREJEITADA:
		return true
	case CobRNotificationTentativasAtualizacaoStatusSOLICITADA:
		return true
	default:
		return false
	}
}

const (
	CobRNotificationTentativasRejeicaoCodigoAB10 CobRNotificationTentativasRejeicaoCodigo = "AB10"
	CobRNotificationTentativasRejeicaoCodigoAC05 CobRNotificationTentativasRejeicaoCodigo = "AC05"
	CobRNotificationTentativasRejeicaoCodigoAC06 CobRNotificationTentativasRejeicaoCodigo = "AC06"
	CobRNotificationTentativasRejeicaoCodigoAM02 CobRNotificationTentativasRejeicaoCodigo = "AM02"
	CobRNotificationTentativasRejeicaoCodigoAM09 CobRNotificationTentativasRejeicaoCodigo = "AM09"
	CobRNotificationTentativasRejeicaoCodigoDENC CobRNotificationTentativasRejeicaoCodigo = "DENC"
	CobRNotificationTentativasRejeicaoCodigoDS27 CobRNotificationTentativasRejeicaoCodigo = "DS27"
	CobRNotificationTentativasRejeicaoCodigoDTED CobRNotificationTentativasRejeicaoCodigo = "DTED"
	CobRNotificationTentativasRejeicaoCodigoDTNT CobRNotificationTentativasRejeicaoCodigo = "DTNT"
	CobRNotificationTentativasRejeicaoCodigoFBRD CobRNotificationTentativasRejeicaoCodigo = "FBRD"
	CobRNotificationTentativasRejeicaoCodigoIRNT CobRNotificationTentativasRejeicaoCodigo = "IRNT"
	CobRNotificationTentativasRejeicaoCodigoMIDI CobRNotificationTentativasRejeicaoCodigo = "MIDI"
	CobRNotificationTentativasRejeicaoCodigoMSUC CobRNotificationTentativasRejeicaoCodigo = "MSUC"
	CobRNotificationTentativasRejeicaoCodigoNIEC CobRNotificationTentativasRejeicaoCodigo = "NIEC"
	CobRNotificationTentativasRejeicaoCodigoNIPA CobRNotificationTentativasRejeicaoCodigo = "NIPA"
	CobRNotificationTentativasRejeicaoCodigoNITX CobRNotificationTentativasRejeicaoCodigo = "NITX"
	CobRNotificationTentativasRejeicaoCodigoQUNT CobRNotificationTentativasRejeicaoCodigo = "QUNT"
	CobRNotificationTentativasRejeicaoCodigoRC09 CobRNotificationTentativasRejeicaoCodigo = "RC09"
	CobRNotificationTentativasRejeicaoCodigoUDEI CobRNotificationTentativasRejeicaoCodigo = "UDEI"
)

func (e CobRNotificationTentativasRejeicaoCodigo) Valid() bool {
	switch e {
	case CobRNotificationTentativasRejeicaoCodigoAB10:
		return true
	case CobRNotificationTentativasRejeicaoCodigoAC05:
		return true
	case CobRNotificationTentativasRejeicaoCodigoAC06:
		return true
	case CobRNotificationTentativasRejeicaoCodigoAM02:
		return true
	case CobRNotificationTentativasRejeicaoCodigoAM09:
		return true
	case CobRNotificationTentativasRejeicaoCodigoDENC:
		return true
	case CobRNotificationTentativasRejeicaoCodigoDS27:
		return true
	case CobRNotificationTentativasRejeicaoCodigoDTED:
		return true
	case CobRNotificationTentativasRejeicaoCodigoDTNT:
		return true
	case CobRNotificationTentativasRejeicaoCodigoFBRD:
		return true
	case CobRNotificationTentativasRejeicaoCodigoIRNT:
		return true
	case CobRNotificationTentativasRejeicaoCodigoMIDI:
		return true
	case CobRNotificationTentativasRejeicaoCodigoMSUC:
		return true
	case CobRNotificationTentativasRejeicaoCodigoNIEC:
		return true
	case CobRNotificationTentativasRejeicaoCodigoNIPA:
		return true
	case CobRNotificationTentativasRejeicaoCodigoNITX:
		return true
	case CobRNotificationTentativasRejeicaoCodigoQUNT:
		return true
	case CobRNotificationTentativasRejeicaoCodigoRC09:
		return true
	case CobRNotificationTentativasRejeicaoCodigoUDEI:
		return true
	default:
		return false
	}
}

const (
	CobRNotificationTentativasStatusAGENDADA   CobRNotificationTentativasStatus = "AGENDADA"
	CobRNotificationTentativasStatusCANCELADA  CobRNotificationTentativasStatus = "CANCELADA"
	CobRNotificationTentativasStatusEXPIRADA   CobRNotificationTentativasStatus = "EXPIRADA"
	CobRNotificationTentativasStatusPAGA       CobRNotificationTentativasStatus = "PAGA"
	CobRNotificationTentativasStatusREJEITADA  CobRNotificationTentativasStatus = "REJEITADA"
	CobRNotificationTentativasStatusSOLICITADA CobRNotificationTentativasStatus = "SOLICITADA"
)

func (e CobRNotificationTentativasStatus) Valid() bool {
	switch e {
	case CobRNotificationTentativasStatusAGENDADA:
		return true
	case CobRNotificationTentativasStatusCANCELADA:
		return true
	case CobRNotificationTentativasStatusEXPIRADA:
		return true
	case CobRNotificationTentativasStatusPAGA:
		return true
	case CobRNotificationTentativasStatusREJEITADA:
		return true
	case CobRNotificationTentativasStatusSOLICITADA:
		return true
	default:
		return false
	}
}

const (
	CobRNotificationTentativasTipoAGND CobRNotificationTentativasTipo = "AGND"
	CobRNotificationTentativasTipoNTAG CobRNotificationTentativasTipo = "NTAG"
	CobRNotificationTentativasTipoRIFL CobRNotificationTentativasTipo = "RIFL"
)

func (e CobRNotificationTentativasTipo) Valid() bool {
	switch e {
	case CobRNotificationTentativasTipoAGND:
		return true
	case CobRNotificationTentativasTipoNTAG:
		return true
	case CobRNotificationTentativasTipoRIFL:
		return true
	default:
		return false
	}
}

const (
	CobRStatusStatusATIVA     CobRStatusStatus = "ATIVA"
	CobRStatusStatusCANCELADA CobRStatusStatus = "CANCELADA"
	CobRStatusStatusCONCLUIDA CobRStatusStatus = "CONCLUIDA"
	CobRStatusStatusCRIADA    CobRStatusStatus = "CRIADA"
	CobRStatusStatusEXPIRADA  CobRStatusStatus = "EXPIRADA"
	CobRStatusStatusREJEITADA CobRStatusStatus = "REJEITADA"
)

func (e CobRStatusStatus) Valid() bool {
	switch e {
	case CobRStatusStatusATIVA:
		return true
	case CobRStatusStatusCANCELADA:
		return true
	case CobRStatusStatusCONCLUIDA:
		return true
	case CobRStatusStatusCRIADA:
		return true
	case CobRStatusStatusEXPIRADA:
		return true
	case CobRStatusStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	CobRStatusRevisadaStatusCANCELADA CobRStatusRevisadaStatus = "CANCELADA"
)

func (e CobRStatusRevisadaStatus) Valid() bool {
	switch e {
	case CobRStatusRevisadaStatusCANCELADA:
		return true
	default:
		return false
	}
}

const (
	CobRTentativasTentativasAtualizacaoStatusAGENDADA   CobRTentativasTentativasAtualizacaoStatus = "AGENDADA"
	CobRTentativasTentativasAtualizacaoStatusCANCELADA  CobRTentativasTentativasAtualizacaoStatus = "CANCELADA"
	CobRTentativasTentativasAtualizacaoStatusEXPIRADA   CobRTentativasTentativasAtualizacaoStatus = "EXPIRADA"
	CobRTentativasTentativasAtualizacaoStatusPAGA       CobRTentativasTentativasAtualizacaoStatus = "PAGA"
	CobRTentativasTentativasAtualizacaoStatusREJEITADA  CobRTentativasTentativasAtualizacaoStatus = "REJEITADA"
	CobRTentativasTentativasAtualizacaoStatusSOLICITADA CobRTentativasTentativasAtualizacaoStatus = "SOLICITADA"
)

func (e CobRTentativasTentativasAtualizacaoStatus) Valid() bool {
	switch e {
	case CobRTentativasTentativasAtualizacaoStatusAGENDADA:
		return true
	case CobRTentativasTentativasAtualizacaoStatusCANCELADA:
		return true
	case CobRTentativasTentativasAtualizacaoStatusEXPIRADA:
		return true
	case CobRTentativasTentativasAtualizacaoStatusPAGA:
		return true
	case CobRTentativasTentativasAtualizacaoStatusREJEITADA:
		return true
	case CobRTentativasTentativasAtualizacaoStatusSOLICITADA:
		return true
	default:
		return false
	}
}

const (
	CobRTentativasTentativasRejeicaoCodigoAB10 CobRTentativasTentativasRejeicaoCodigo = "AB10"
	CobRTentativasTentativasRejeicaoCodigoAC05 CobRTentativasTentativasRejeicaoCodigo = "AC05"
	CobRTentativasTentativasRejeicaoCodigoAC06 CobRTentativasTentativasRejeicaoCodigo = "AC06"
	CobRTentativasTentativasRejeicaoCodigoAM02 CobRTentativasTentativasRejeicaoCodigo = "AM02"
	CobRTentativasTentativasRejeicaoCodigoAM09 CobRTentativasTentativasRejeicaoCodigo = "AM09"
	CobRTentativasTentativasRejeicaoCodigoDENC CobRTentativasTentativasRejeicaoCodigo = "DENC"
	CobRTentativasTentativasRejeicaoCodigoDS27 CobRTentativasTentativasRejeicaoCodigo = "DS27"
	CobRTentativasTentativasRejeicaoCodigoDTED CobRTentativasTentativasRejeicaoCodigo = "DTED"
	CobRTentativasTentativasRejeicaoCodigoDTNT CobRTentativasTentativasRejeicaoCodigo = "DTNT"
	CobRTentativasTentativasRejeicaoCodigoFBRD CobRTentativasTentativasRejeicaoCodigo = "FBRD"
	CobRTentativasTentativasRejeicaoCodigoIRNT CobRTentativasTentativasRejeicaoCodigo = "IRNT"
	CobRTentativasTentativasRejeicaoCodigoMIDI CobRTentativasTentativasRejeicaoCodigo = "MIDI"
	CobRTentativasTentativasRejeicaoCodigoMSUC CobRTentativasTentativasRejeicaoCodigo = "MSUC"
	CobRTentativasTentativasRejeicaoCodigoNIEC CobRTentativasTentativasRejeicaoCodigo = "NIEC"
	CobRTentativasTentativasRejeicaoCodigoNIPA CobRTentativasTentativasRejeicaoCodigo = "NIPA"
	CobRTentativasTentativasRejeicaoCodigoNITX CobRTentativasTentativasRejeicaoCodigo = "NITX"
	CobRTentativasTentativasRejeicaoCodigoQUNT CobRTentativasTentativasRejeicaoCodigo = "QUNT"
	CobRTentativasTentativasRejeicaoCodigoRC09 CobRTentativasTentativasRejeicaoCodigo = "RC09"
	CobRTentativasTentativasRejeicaoCodigoUDEI CobRTentativasTentativasRejeicaoCodigo = "UDEI"
)

func (e CobRTentativasTentativasRejeicaoCodigo) Valid() bool {
	switch e {
	case CobRTentativasTentativasRejeicaoCodigoAB10:
		return true
	case CobRTentativasTentativasRejeicaoCodigoAC05:
		return true
	case CobRTentativasTentativasRejeicaoCodigoAC06:
		return true
	case CobRTentativasTentativasRejeicaoCodigoAM02:
		return true
	case CobRTentativasTentativasRejeicaoCodigoAM09:
		return true
	case CobRTentativasTentativasRejeicaoCodigoDENC:
		return true
	case CobRTentativasTentativasRejeicaoCodigoDS27:
		return true
	case CobRTentativasTentativasRejeicaoCodigoDTED:
		return true
	case CobRTentativasTentativasRejeicaoCodigoDTNT:
		return true
	case CobRTentativasTentativasRejeicaoCodigoFBRD:
		return true
	case CobRTentativasTentativasRejeicaoCodigoIRNT:
		return true
	case CobRTentativasTentativasRejeicaoCodigoMIDI:
		return true
	case CobRTentativasTentativasRejeicaoCodigoMSUC:
		return true
	case CobRTentativasTentativasRejeicaoCodigoNIEC:
		return true
	case CobRTentativasTentativasRejeicaoCodigoNIPA:
		return true
	case CobRTentativasTentativasRejeicaoCodigoNITX:
		return true
	case CobRTentativasTentativasRejeicaoCodigoQUNT:
		return true
	case CobRTentativasTentativasRejeicaoCodigoRC09:
		return true
	case CobRTentativasTentativasRejeicaoCodigoUDEI:
		return true
	default:
		return false
	}
}

const (
	CobRTentativasTentativasStatusAGENDADA   CobRTentativasTentativasStatus = "AGENDADA"
	CobRTentativasTentativasStatusCANCELADA  CobRTentativasTentativasStatus = "CANCELADA"
	CobRTentativasTentativasStatusEXPIRADA   CobRTentativasTentativasStatus = "EXPIRADA"
	CobRTentativasTentativasStatusPAGA       CobRTentativasTentativasStatus = "PAGA"
	CobRTentativasTentativasStatusREJEITADA  CobRTentativasTentativasStatus = "REJEITADA"
	CobRTentativasTentativasStatusSOLICITADA CobRTentativasTentativasStatus = "SOLICITADA"
)

func (e CobRTentativasTentativasStatus) Valid() bool {
	switch e {
	case CobRTentativasTentativasStatusAGENDADA:
		return true
	case CobRTentativasTentativasStatusCANCELADA:
		return true
	case CobRTentativasTentativasStatusEXPIRADA:
		return true
	case CobRTentativasTentativasStatusPAGA:
		return true
	case CobRTentativasTentativasStatusREJEITADA:
		return true
	case CobRTentativasTentativasStatusSOLICITADA:
		return true
	default:
		return false
	}
}

const (
	CobRTentativasTentativasTipoAGND CobRTentativasTentativasTipo = "AGND"
	CobRTentativasTentativasTipoNTAG CobRTentativasTentativasTipo = "NTAG"
	CobRTentativasTentativasTipoRIFL CobRTentativasTentativasTipo = "RIFL"
)

func (e CobRTentativasTentativasTipo) Valid() bool {
	switch e {
	case CobRTentativasTentativasTipoAGND:
		return true
	case CobRTentativasTentativasTipoNTAG:
		return true
	case CobRTentativasTentativasTipoRIFL:
		return true
	default:
		return false
	}
}

const (
	CobRevisadaStatusREMOVIDAPELOUSUARIORECEBEDOR CobRevisadaStatus = "REMOVIDA_PELO_USUARIO_RECEBEDOR"
)

func (e CobRevisadaStatus) Valid() bool {
	switch e {
	case CobRevisadaStatusREMOVIDAPELOUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	CobSolicitadaValorRetirada0SaqueModalidadeAgenteAGFSS CobSolicitadaValorRetirada0SaqueModalidadeAgente = "AGFSS"
	CobSolicitadaValorRetirada0SaqueModalidadeAgenteAGPSS CobSolicitadaValorRetirada0SaqueModalidadeAgente = "AGPSS"
	CobSolicitadaValorRetirada0SaqueModalidadeAgenteAGTEC CobSolicitadaValorRetirada0SaqueModalidadeAgente = "AGTEC"
	CobSolicitadaValorRetirada0SaqueModalidadeAgenteAGTOT CobSolicitadaValorRetirada0SaqueModalidadeAgente = "AGTOT"
)

func (e CobSolicitadaValorRetirada0SaqueModalidadeAgente) Valid() bool {
	switch e {
	case CobSolicitadaValorRetirada0SaqueModalidadeAgenteAGFSS:
		return true
	case CobSolicitadaValorRetirada0SaqueModalidadeAgenteAGPSS:
		return true
	case CobSolicitadaValorRetirada0SaqueModalidadeAgenteAGTEC:
		return true
	case CobSolicitadaValorRetirada0SaqueModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	CobSolicitadaValorRetirada1TrocoModalidadeAgenteAGTEC CobSolicitadaValorRetirada1TrocoModalidadeAgente = "AGTEC"
	CobSolicitadaValorRetirada1TrocoModalidadeAgenteAGTOT CobSolicitadaValorRetirada1TrocoModalidadeAgente = "AGTOT"
)

func (e CobSolicitadaValorRetirada1TrocoModalidadeAgente) Valid() bool {
	switch e {
	case CobSolicitadaValorRetirada1TrocoModalidadeAgenteAGTEC:
		return true
	case CobSolicitadaValorRetirada1TrocoModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	CobStatusATIVA                        CobStatus = "ATIVA"
	CobStatusCONCLUIDA                    CobStatus = "CONCLUIDA"
	CobStatusREMOVIDAPELOPSP              CobStatus = "REMOVIDA_PELO_PSP"
	CobStatusREMOVIDAPELOUSUARIORECEBEDOR CobStatus = "REMOVIDA_PELO_USUARIO_RECEBEDOR"
)

func (e CobStatus) Valid() bool {
	switch e {
	case CobStatusATIVA:
		return true
	case CobStatusCONCLUIDA:
		return true
	case CobStatusREMOVIDAPELOPSP:
		return true
	case CobStatusREMOVIDAPELOUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	CobVCompletaLocTipoCobCob  CobVCompletaLocTipoCob = "cob"
	CobVCompletaLocTipoCobCobv CobVCompletaLocTipoCob = "cobv"
)

func (e CobVCompletaLocTipoCob) Valid() bool {
	switch e {
	case CobVCompletaLocTipoCobCob:
		return true
	case CobVCompletaLocTipoCobCobv:
		return true
	default:
		return false
	}
}

const (
	CobVGeradaLocTipoCobCob  CobVGeradaLocTipoCob = "cob"
	CobVGeradaLocTipoCobCobv CobVGeradaLocTipoCob = "cobv"
)

func (e CobVGeradaLocTipoCob) Valid() bool {
	switch e {
	case CobVGeradaLocTipoCobCob:
		return true
	case CobVGeradaLocTipoCobCobv:
		return true
	default:
		return false
	}
}

const (
	CobVRevisadaStatusREMOVIDAPELOUSUARIORECEBEDOR CobVRevisadaStatus = "REMOVIDA_PELO_USUARIO_RECEBEDOR"
)

func (e CobVRevisadaStatus) Valid() bool {
	switch e {
	case CobVRevisadaStatusREMOVIDAPELOUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	CobVStatusATIVA                        CobVStatus = "ATIVA"
	CobVStatusCONCLUIDA                    CobVStatus = "CONCLUIDA"
	CobVStatusREMOVIDAPELOPSP              CobVStatus = "REMOVIDA_PELO_PSP"
	CobVStatusREMOVIDAPELOUSUARIORECEBEDOR CobVStatus = "REMOVIDA_PELO_USUARIO_RECEBEDOR"
)

func (e CobVStatus) Valid() bool {
	switch e {
	case CobVStatusATIVA:
		return true
	case CobVStatusCONCLUIDA:
		return true
	case CobVStatusREMOVIDAPELOPSP:
		return true
	case CobVStatusREMOVIDAPELOUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	CobValorRetirada0SaqueModalidadeAgenteAGFSS CobValorRetirada0SaqueModalidadeAgente = "AGFSS"
	CobValorRetirada0SaqueModalidadeAgenteAGPSS CobValorRetirada0SaqueModalidadeAgente = "AGPSS"
	CobValorRetirada0SaqueModalidadeAgenteAGTEC CobValorRetirada0SaqueModalidadeAgente = "AGTEC"
	CobValorRetirada0SaqueModalidadeAgenteAGTOT CobValorRetirada0SaqueModalidadeAgente = "AGTOT"
)

func (e CobValorRetirada0SaqueModalidadeAgente) Valid() bool {
	switch e {
	case CobValorRetirada0SaqueModalidadeAgenteAGFSS:
		return true
	case CobValorRetirada0SaqueModalidadeAgenteAGPSS:
		return true
	case CobValorRetirada0SaqueModalidadeAgenteAGTEC:
		return true
	case CobValorRetirada0SaqueModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	CobValorRetirada1TrocoModalidadeAgenteAGTEC CobValorRetirada1TrocoModalidadeAgente = "AGTEC"
	CobValorRetirada1TrocoModalidadeAgenteAGTOT CobValorRetirada1TrocoModalidadeAgente = "AGTOT"
)

func (e CobValorRetirada1TrocoModalidadeAgente) Valid() bool {
	switch e {
	case CobValorRetirada1TrocoModalidadeAgenteAGTEC:
		return true
	case CobValorRetirada1TrocoModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	CobsConsultadasCobsLocTipoCobCob  CobsConsultadasCobsLocTipoCob = "cob"
	CobsConsultadasCobsLocTipoCobCobv CobsConsultadasCobsLocTipoCob = "cobv"
)

func (e CobsConsultadasCobsLocTipoCob) Valid() bool {
	switch e {
	case CobsConsultadasCobsLocTipoCobCob:
		return true
	case CobsConsultadasCobsLocTipoCobCobv:
		return true
	default:
		return false
	}
}

const (
	CobsConsultadasCobsValorRetirada0SaqueModalidadeAgenteAGFSS CobsConsultadasCobsValorRetirada0SaqueModalidadeAgente = "AGFSS"
	CobsConsultadasCobsValorRetirada0SaqueModalidadeAgenteAGPSS CobsConsultadasCobsValorRetirada0SaqueModalidadeAgente = "AGPSS"
	CobsConsultadasCobsValorRetirada0SaqueModalidadeAgenteAGTEC CobsConsultadasCobsValorRetirada0SaqueModalidadeAgente = "AGTEC"
	CobsConsultadasCobsValorRetirada0SaqueModalidadeAgenteAGTOT CobsConsultadasCobsValorRetirada0SaqueModalidadeAgente = "AGTOT"
)

func (e CobsConsultadasCobsValorRetirada0SaqueModalidadeAgente) Valid() bool {
	switch e {
	case CobsConsultadasCobsValorRetirada0SaqueModalidadeAgenteAGFSS:
		return true
	case CobsConsultadasCobsValorRetirada0SaqueModalidadeAgenteAGPSS:
		return true
	case CobsConsultadasCobsValorRetirada0SaqueModalidadeAgenteAGTEC:
		return true
	case CobsConsultadasCobsValorRetirada0SaqueModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	CobsConsultadasCobsValorRetirada1TrocoModalidadeAgenteAGTEC CobsConsultadasCobsValorRetirada1TrocoModalidadeAgente = "AGTEC"
	CobsConsultadasCobsValorRetirada1TrocoModalidadeAgenteAGTOT CobsConsultadasCobsValorRetirada1TrocoModalidadeAgente = "AGTOT"
)

func (e CobsConsultadasCobsValorRetirada1TrocoModalidadeAgente) Valid() bool {
	switch e {
	case CobsConsultadasCobsValorRetirada1TrocoModalidadeAgenteAGTEC:
		return true
	case CobsConsultadasCobsValorRetirada1TrocoModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	CobsVConsultadasCobsLocTipoCobCob  CobsVConsultadasCobsLocTipoCob = "cob"
	CobsVConsultadasCobsLocTipoCobCobv CobsVConsultadasCobsLocTipoCob = "cobv"
)

func (e CobsVConsultadasCobsLocTipoCob) Valid() bool {
	switch e {
	case CobsVConsultadasCobsLocTipoCobCob:
		return true
	case CobsVConsultadasCobsLocTipoCobCobv:
		return true
	default:
		return false
	}
}

const (
	CORRENTE  DadosBancariosRecebedorTipoConta = "CORRENTE"
	PAGAMENTO DadosBancariosRecebedorTipoConta = "PAGAMENTO"
	POUPANCA  DadosBancariosRecebedorTipoConta = "POUPANCA"
)

func (e DadosBancariosRecebedorTipoConta) Valid() bool {
	switch e {
	case CORRENTE:
		return true
	case PAGAMENTO:
		return true
	case POUPANCA:
		return true
	default:
		return false
	}
}

const (
	DevolucaoStatusDEVOLVIDO       DevolucaoStatus = "DEVOLVIDO"
	DevolucaoStatusEMPROCESSAMENTO DevolucaoStatus = "EM_PROCESSAMENTO"
	DevolucaoStatusNAOREALIZADO    DevolucaoStatus = "NAO_REALIZADO"
)

func (e DevolucaoStatus) Valid() bool {
	switch e {
	case DevolucaoStatusDEVOLVIDO:
		return true
	case DevolucaoStatusEMPROCESSAMENTO:
		return true
	case DevolucaoStatusNAOREALIZADO:
		return true
	default:
		return false
	}
}

const (
	DevolucaoNaturezaMEDFRAUDE        DevolucaoNatureza = "MED_FRAUDE"
	DevolucaoNaturezaMEDOPERACIONAL   DevolucaoNatureza = "MED_OPERACIONAL"
	DevolucaoNaturezaMEDPIXAUTOMATICO DevolucaoNatureza = "MED_PIX_AUTOMATICO"
	DevolucaoNaturezaORIGINAL         DevolucaoNatureza = "ORIGINAL"
	DevolucaoNaturezaRETIRADA         DevolucaoNatureza = "RETIRADA"
)

func (e DevolucaoNatureza) Valid() bool {
	switch e {
	case DevolucaoNaturezaMEDFRAUDE:
		return true
	case DevolucaoNaturezaMEDOPERACIONAL:
		return true
	case DevolucaoNaturezaMEDPIXAUTOMATICO:
		return true
	case DevolucaoNaturezaORIGINAL:
		return true
	case DevolucaoNaturezaRETIRADA:
		return true
	default:
		return false
	}
}

const (
	DevolucaoNaturezaPixAutomaticoMEDFRAUDE        DevolucaoNaturezaPixAutomatico = "MED_FRAUDE"
	DevolucaoNaturezaPixAutomaticoMEDPIXAUTOMATICO DevolucaoNaturezaPixAutomatico = "MED_PIX_AUTOMATICO"
	DevolucaoNaturezaPixAutomaticoORIGINAL         DevolucaoNaturezaPixAutomatico = "ORIGINAL"
)

func (e DevolucaoNaturezaPixAutomatico) Valid() bool {
	switch e {
	case DevolucaoNaturezaPixAutomaticoMEDFRAUDE:
		return true
	case DevolucaoNaturezaPixAutomaticoMEDPIXAUTOMATICO:
		return true
	case DevolucaoNaturezaPixAutomaticoORIGINAL:
		return true
	default:
		return false
	}
}

const (
	DevolucaoPixAutomaticoStatusDEVOLVIDO       DevolucaoPixAutomaticoStatus = "DEVOLVIDO"
	DevolucaoPixAutomaticoStatusEMPROCESSAMENTO DevolucaoPixAutomaticoStatus = "EM_PROCESSAMENTO"
	DevolucaoPixAutomaticoStatusNAOREALIZADO    DevolucaoPixAutomaticoStatus = "NAO_REALIZADO"
)

func (e DevolucaoPixAutomaticoStatus) Valid() bool {
	switch e {
	case DevolucaoPixAutomaticoStatusDEVOLVIDO:
		return true
	case DevolucaoPixAutomaticoStatusEMPROCESSAMENTO:
		return true
	case DevolucaoPixAutomaticoStatusNAOREALIZADO:
		return true
	default:
		return false
	}
}

const (
	DevolucaoSolicitadaNaturezaORIGINAL DevolucaoSolicitadaNatureza = "ORIGINAL"
	DevolucaoSolicitadaNaturezaRETIRADA DevolucaoSolicitadaNatureza = "RETIRADA"
)

func (e DevolucaoSolicitadaNatureza) Valid() bool {
	switch e {
	case DevolucaoSolicitadaNaturezaORIGINAL:
		return true
	case DevolucaoSolicitadaNaturezaRETIRADA:
		return true
	default:
		return false
	}
}

const (
	InfoBaseChaveTipoPix InfoBaseChaveTipo = "pix"
)

func (e InfoBaseChaveTipo) Valid() bool {
	switch e {
	case InfoBaseChaveTipoPix:
		return true
	default:
		return false
	}
}

const (
	LoteCobVConsultadoCobsvStatusCRIADA          LoteCobVConsultadoCobsvStatus = "CRIADA"
	LoteCobVConsultadoCobsvStatusEMPROCESSAMENTO LoteCobVConsultadoCobsvStatus = "EM_PROCESSAMENTO"
	LoteCobVConsultadoCobsvStatusNEGADA          LoteCobVConsultadoCobsvStatus = "NEGADA"
)

func (e LoteCobVConsultadoCobsvStatus) Valid() bool {
	switch e {
	case LoteCobVConsultadoCobsvStatusCRIADA:
		return true
	case LoteCobVConsultadoCobsvStatusEMPROCESSAMENTO:
		return true
	case LoteCobVConsultadoCobsvStatusNEGADA:
		return true
	default:
		return false
	}
}

const (
	ParametrosConsultaPayloadLocationTipoCobCob  ParametrosConsultaPayloadLocationTipoCob = "cob"
	ParametrosConsultaPayloadLocationTipoCobCobv ParametrosConsultaPayloadLocationTipoCob = "cobv"
)

func (e ParametrosConsultaPayloadLocationTipoCob) Valid() bool {
	switch e {
	case ParametrosConsultaPayloadLocationTipoCobCob:
		return true
	case ParametrosConsultaPayloadLocationTipoCobCobv:
		return true
	default:
		return false
	}
}

const (
	PayloadLocationTipoCobCob  PayloadLocationTipoCob = "cob"
	PayloadLocationTipoCobCobv PayloadLocationTipoCob = "cobv"
)

func (e PayloadLocationTipoCob) Valid() bool {
	switch e {
	case PayloadLocationTipoCobCob:
		return true
	case PayloadLocationTipoCobCobv:
		return true
	default:
		return false
	}
}

const (
	PayloadLocationCompletaTipoCobCob  PayloadLocationCompletaTipoCob = "cob"
	PayloadLocationCompletaTipoCobCobv PayloadLocationCompletaTipoCob = "cobv"
)

func (e PayloadLocationCompletaTipoCob) Valid() bool {
	switch e {
	case PayloadLocationCompletaTipoCobCob:
		return true
	case PayloadLocationCompletaTipoCobCobv:
		return true
	default:
		return false
	}
}

const (
	Rec PayloadLocationRecSolicitadaTipo = "rec"
)

func (e PayloadLocationRecSolicitadaTipo) Valid() bool {
	switch e {
	case Rec:
		return true
	default:
		return false
	}
}

const (
	PayloadLocationSolicitadaTipoCobCob  PayloadLocationSolicitadaTipoCob = "cob"
	PayloadLocationSolicitadaTipoCobCobv PayloadLocationSolicitadaTipoCob = "cobv"
)

func (e PayloadLocationSolicitadaTipoCob) Valid() bool {
	switch e {
	case PayloadLocationSolicitadaTipoCobCob:
		return true
	case PayloadLocationSolicitadaTipoCobCobv:
		return true
	default:
		return false
	}
}

const (
	PixValorSaqueSaqueModalidadeAgenteAGFSS PixValorSaqueSaqueModalidadeAgente = "AGFSS"
	PixValorSaqueSaqueModalidadeAgenteAGPSS PixValorSaqueSaqueModalidadeAgente = "AGPSS"
	PixValorSaqueSaqueModalidadeAgenteAGTEC PixValorSaqueSaqueModalidadeAgente = "AGTEC"
	PixValorSaqueSaqueModalidadeAgenteAGTOT PixValorSaqueSaqueModalidadeAgente = "AGTOT"
)

func (e PixValorSaqueSaqueModalidadeAgente) Valid() bool {
	switch e {
	case PixValorSaqueSaqueModalidadeAgenteAGFSS:
		return true
	case PixValorSaqueSaqueModalidadeAgenteAGPSS:
		return true
	case PixValorSaqueSaqueModalidadeAgenteAGTEC:
		return true
	case PixValorSaqueSaqueModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	PixValorTrocoTrocoModalidadeAgenteAGTEC PixValorTrocoTrocoModalidadeAgente = "AGTEC"
	PixValorTrocoTrocoModalidadeAgenteAGTOT PixValorTrocoTrocoModalidadeAgente = "AGTOT"
)

func (e PixValorTrocoTrocoModalidadeAgente) Valid() bool {
	switch e {
	case PixValorTrocoTrocoModalidadeAgenteAGTEC:
		return true
	case PixValorTrocoTrocoModalidadeAgenteAGTOT:
		return true
	default:
		return false
	}
}

const (
	RecAtivacaoAtivacaoTipoJornadaAGUARDANDODEFINICAO RecAtivacaoAtivacaoTipoJornada = "AGUARDANDO_DEFINICAO"
	RecAtivacaoAtivacaoTipoJornadaJORNADA1            RecAtivacaoAtivacaoTipoJornada = "JORNADA_1"
	RecAtivacaoAtivacaoTipoJornadaJORNADA2            RecAtivacaoAtivacaoTipoJornada = "JORNADA_2"
	RecAtivacaoAtivacaoTipoJornadaJORNADA3            RecAtivacaoAtivacaoTipoJornada = "JORNADA_3"
	RecAtivacaoAtivacaoTipoJornadaJORNADA4            RecAtivacaoAtivacaoTipoJornada = "JORNADA_4"
)

func (e RecAtivacaoAtivacaoTipoJornada) Valid() bool {
	switch e {
	case RecAtivacaoAtivacaoTipoJornadaAGUARDANDODEFINICAO:
		return true
	case RecAtivacaoAtivacaoTipoJornadaJORNADA1:
		return true
	case RecAtivacaoAtivacaoTipoJornadaJORNADA2:
		return true
	case RecAtivacaoAtivacaoTipoJornadaJORNADA3:
		return true
	case RecAtivacaoAtivacaoTipoJornadaJORNADA4:
		return true
	default:
		return false
	}
}

const (
	RecAtualizacaoAtualizacaoStatusAPROVADA  RecAtualizacaoAtualizacaoStatus = "APROVADA"
	RecAtualizacaoAtualizacaoStatusCANCELADA RecAtualizacaoAtualizacaoStatus = "CANCELADA"
	RecAtualizacaoAtualizacaoStatusCRIADA    RecAtualizacaoAtualizacaoStatus = "CRIADA"
	RecAtualizacaoAtualizacaoStatusEXPIRADA  RecAtualizacaoAtualizacaoStatus = "EXPIRADA"
	RecAtualizacaoAtualizacaoStatusREJEITADA RecAtualizacaoAtualizacaoStatus = "REJEITADA"
)

func (e RecAtualizacaoAtualizacaoStatus) Valid() bool {
	switch e {
	case RecAtualizacaoAtualizacaoStatusAPROVADA:
		return true
	case RecAtualizacaoAtualizacaoStatusCANCELADA:
		return true
	case RecAtualizacaoAtualizacaoStatusCRIADA:
		return true
	case RecAtualizacaoAtualizacaoStatusEXPIRADA:
		return true
	case RecAtualizacaoAtualizacaoStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	RecBaseCalendarioPeriodicidadeANUAL      RecBaseCalendarioPeriodicidade = "ANUAL"
	RecBaseCalendarioPeriodicidadeMENSAL     RecBaseCalendarioPeriodicidade = "MENSAL"
	RecBaseCalendarioPeriodicidadeSEMANAL    RecBaseCalendarioPeriodicidade = "SEMANAL"
	RecBaseCalendarioPeriodicidadeSEMESTRAL  RecBaseCalendarioPeriodicidade = "SEMESTRAL"
	RecBaseCalendarioPeriodicidadeTRIMESTRAL RecBaseCalendarioPeriodicidade = "TRIMESTRAL"
)

func (e RecBaseCalendarioPeriodicidade) Valid() bool {
	switch e {
	case RecBaseCalendarioPeriodicidadeANUAL:
		return true
	case RecBaseCalendarioPeriodicidadeMENSAL:
		return true
	case RecBaseCalendarioPeriodicidadeSEMANAL:
		return true
	case RecBaseCalendarioPeriodicidadeSEMESTRAL:
		return true
	case RecBaseCalendarioPeriodicidadeTRIMESTRAL:
		return true
	default:
		return false
	}
}

const (
	RecCompletaAtivacaoTipoJornadaAGUARDANDODEFINICAO RecCompletaAtivacaoTipoJornada = "AGUARDANDO_DEFINICAO"
	RecCompletaAtivacaoTipoJornadaJORNADA1            RecCompletaAtivacaoTipoJornada = "JORNADA_1"
	RecCompletaAtivacaoTipoJornadaJORNADA2            RecCompletaAtivacaoTipoJornada = "JORNADA_2"
	RecCompletaAtivacaoTipoJornadaJORNADA3            RecCompletaAtivacaoTipoJornada = "JORNADA_3"
	RecCompletaAtivacaoTipoJornadaJORNADA4            RecCompletaAtivacaoTipoJornada = "JORNADA_4"
)

func (e RecCompletaAtivacaoTipoJornada) Valid() bool {
	switch e {
	case RecCompletaAtivacaoTipoJornadaAGUARDANDODEFINICAO:
		return true
	case RecCompletaAtivacaoTipoJornadaJORNADA1:
		return true
	case RecCompletaAtivacaoTipoJornadaJORNADA2:
		return true
	case RecCompletaAtivacaoTipoJornadaJORNADA3:
		return true
	case RecCompletaAtivacaoTipoJornadaJORNADA4:
		return true
	default:
		return false
	}
}

const (
	RecCompletaAtualizacaoStatusAPROVADA  RecCompletaAtualizacaoStatus = "APROVADA"
	RecCompletaAtualizacaoStatusCANCELADA RecCompletaAtualizacaoStatus = "CANCELADA"
	RecCompletaAtualizacaoStatusCRIADA    RecCompletaAtualizacaoStatus = "CRIADA"
	RecCompletaAtualizacaoStatusEXPIRADA  RecCompletaAtualizacaoStatus = "EXPIRADA"
	RecCompletaAtualizacaoStatusREJEITADA RecCompletaAtualizacaoStatus = "REJEITADA"
)

func (e RecCompletaAtualizacaoStatus) Valid() bool {
	switch e {
	case RecCompletaAtualizacaoStatusAPROVADA:
		return true
	case RecCompletaAtualizacaoStatusCANCELADA:
		return true
	case RecCompletaAtualizacaoStatusCRIADA:
		return true
	case RecCompletaAtualizacaoStatusEXPIRADA:
		return true
	case RecCompletaAtualizacaoStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	RecCompletaCalendarioPeriodicidadeANUAL      RecCompletaCalendarioPeriodicidade = "ANUAL"
	RecCompletaCalendarioPeriodicidadeMENSAL     RecCompletaCalendarioPeriodicidade = "MENSAL"
	RecCompletaCalendarioPeriodicidadeSEMANAL    RecCompletaCalendarioPeriodicidade = "SEMANAL"
	RecCompletaCalendarioPeriodicidadeSEMESTRAL  RecCompletaCalendarioPeriodicidade = "SEMESTRAL"
	RecCompletaCalendarioPeriodicidadeTRIMESTRAL RecCompletaCalendarioPeriodicidade = "TRIMESTRAL"
)

func (e RecCompletaCalendarioPeriodicidade) Valid() bool {
	switch e {
	case RecCompletaCalendarioPeriodicidadeANUAL:
		return true
	case RecCompletaCalendarioPeriodicidadeMENSAL:
		return true
	case RecCompletaCalendarioPeriodicidadeSEMANAL:
		return true
	case RecCompletaCalendarioPeriodicidadeSEMESTRAL:
		return true
	case RecCompletaCalendarioPeriodicidadeTRIMESTRAL:
		return true
	default:
		return false
	}
}

const (
	RecCompletaDadosQRJornadaJORNADA2 RecCompletaDadosQRJornada = "JORNADA_2"
	RecCompletaDadosQRJornadaJORNADA3 RecCompletaDadosQRJornada = "JORNADA_3"
	RecCompletaDadosQRJornadaJORNADA4 RecCompletaDadosQRJornada = "JORNADA_4"
)

func (e RecCompletaDadosQRJornada) Valid() bool {
	switch e {
	case RecCompletaDadosQRJornadaJORNADA2:
		return true
	case RecCompletaDadosQRJornadaJORNADA3:
		return true
	case RecCompletaDadosQRJornadaJORNADA4:
		return true
	default:
		return false
	}
}

const (
	RecCompletaEncerramento0RejeicaoCodigoAP13 RecCompletaEncerramento0RejeicaoCodigo = "AP13"
	RecCompletaEncerramento0RejeicaoCodigoAP14 RecCompletaEncerramento0RejeicaoCodigo = "AP14"
	RecCompletaEncerramento0RejeicaoCodigoAP15 RecCompletaEncerramento0RejeicaoCodigo = "AP15"
)

func (e RecCompletaEncerramento0RejeicaoCodigo) Valid() bool {
	switch e {
	case RecCompletaEncerramento0RejeicaoCodigoAP13:
		return true
	case RecCompletaEncerramento0RejeicaoCodigoAP14:
		return true
	case RecCompletaEncerramento0RejeicaoCodigoAP15:
		return true
	default:
		return false
	}
}

const (
	RecCompletaEncerramento1CancelamentoCodigoACCL RecCompletaEncerramento1CancelamentoCodigo = "ACCL"
	RecCompletaEncerramento1CancelamentoCodigoCPCL RecCompletaEncerramento1CancelamentoCodigo = "CPCL"
	RecCompletaEncerramento1CancelamentoCodigoDCSD RecCompletaEncerramento1CancelamentoCodigo = "DCSD"
	RecCompletaEncerramento1CancelamentoCodigoERSL RecCompletaEncerramento1CancelamentoCodigo = "ERSL"
	RecCompletaEncerramento1CancelamentoCodigoFRUD RecCompletaEncerramento1CancelamentoCodigo = "FRUD"
	RecCompletaEncerramento1CancelamentoCodigoPCFD RecCompletaEncerramento1CancelamentoCodigo = "PCFD"
	RecCompletaEncerramento1CancelamentoCodigoSLCR RecCompletaEncerramento1CancelamentoCodigo = "SLCR"
	RecCompletaEncerramento1CancelamentoCodigoSLDB RecCompletaEncerramento1CancelamentoCodigo = "SLDB"
)

func (e RecCompletaEncerramento1CancelamentoCodigo) Valid() bool {
	switch e {
	case RecCompletaEncerramento1CancelamentoCodigoACCL:
		return true
	case RecCompletaEncerramento1CancelamentoCodigoCPCL:
		return true
	case RecCompletaEncerramento1CancelamentoCodigoDCSD:
		return true
	case RecCompletaEncerramento1CancelamentoCodigoERSL:
		return true
	case RecCompletaEncerramento1CancelamentoCodigoFRUD:
		return true
	case RecCompletaEncerramento1CancelamentoCodigoPCFD:
		return true
	case RecCompletaEncerramento1CancelamentoCodigoSLCR:
		return true
	case RecCompletaEncerramento1CancelamentoCodigoSLDB:
		return true
	default:
		return false
	}
}

const (
	RecCompletaEncerramento1CancelamentoSolicitantePSPPAGADOR       RecCompletaEncerramento1CancelamentoSolicitante = "PSP_PAGADOR"
	RecCompletaEncerramento1CancelamentoSolicitantePSPRECEBEDOR     RecCompletaEncerramento1CancelamentoSolicitante = "PSP_RECEBEDOR"
	RecCompletaEncerramento1CancelamentoSolicitanteUSUARIOPAGADOR   RecCompletaEncerramento1CancelamentoSolicitante = "USUARIO_PAGADOR"
	RecCompletaEncerramento1CancelamentoSolicitanteUSUARIORECEBEDOR RecCompletaEncerramento1CancelamentoSolicitante = "USUARIO_RECEBEDOR"
)

func (e RecCompletaEncerramento1CancelamentoSolicitante) Valid() bool {
	switch e {
	case RecCompletaEncerramento1CancelamentoSolicitantePSPPAGADOR:
		return true
	case RecCompletaEncerramento1CancelamentoSolicitantePSPRECEBEDOR:
		return true
	case RecCompletaEncerramento1CancelamentoSolicitanteUSUARIOPAGADOR:
		return true
	case RecCompletaEncerramento1CancelamentoSolicitanteUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	RecCompletaPoliticaRetentativaNAOPERMITE  RecCompletaPoliticaRetentativa = "NAO_PERMITE"
	RecCompletaPoliticaRetentativaPERMITE3R7D RecCompletaPoliticaRetentativa = "PERMITE_3R_7D"
)

func (e RecCompletaPoliticaRetentativa) Valid() bool {
	switch e {
	case RecCompletaPoliticaRetentativaNAOPERMITE:
		return true
	case RecCompletaPoliticaRetentativaPERMITE3R7D:
		return true
	default:
		return false
	}
}

const (
	RecCompletaStatusAPROVADA  RecCompletaStatus = "APROVADA"
	RecCompletaStatusCANCELADA RecCompletaStatus = "CANCELADA"
	RecCompletaStatusCRIADA    RecCompletaStatus = "CRIADA"
	RecCompletaStatusEXPIRADA  RecCompletaStatus = "EXPIRADA"
	RecCompletaStatusREJEITADA RecCompletaStatus = "REJEITADA"
)

func (e RecCompletaStatus) Valid() bool {
	switch e {
	case RecCompletaStatusAPROVADA:
		return true
	case RecCompletaStatusCANCELADA:
		return true
	case RecCompletaStatusCRIADA:
		return true
	case RecCompletaStatusEXPIRADA:
		return true
	case RecCompletaStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	RecCompletaPesquisadaAtivacaoTipoJornadaAGUARDANDODEFINICAO RecCompletaPesquisadaAtivacaoTipoJornada = "AGUARDANDO_DEFINICAO"
	RecCompletaPesquisadaAtivacaoTipoJornadaJORNADA1            RecCompletaPesquisadaAtivacaoTipoJornada = "JORNADA_1"
	RecCompletaPesquisadaAtivacaoTipoJornadaJORNADA2            RecCompletaPesquisadaAtivacaoTipoJornada = "JORNADA_2"
	RecCompletaPesquisadaAtivacaoTipoJornadaJORNADA3            RecCompletaPesquisadaAtivacaoTipoJornada = "JORNADA_3"
	RecCompletaPesquisadaAtivacaoTipoJornadaJORNADA4            RecCompletaPesquisadaAtivacaoTipoJornada = "JORNADA_4"
)

func (e RecCompletaPesquisadaAtivacaoTipoJornada) Valid() bool {
	switch e {
	case RecCompletaPesquisadaAtivacaoTipoJornadaAGUARDANDODEFINICAO:
		return true
	case RecCompletaPesquisadaAtivacaoTipoJornadaJORNADA1:
		return true
	case RecCompletaPesquisadaAtivacaoTipoJornadaJORNADA2:
		return true
	case RecCompletaPesquisadaAtivacaoTipoJornadaJORNADA3:
		return true
	case RecCompletaPesquisadaAtivacaoTipoJornadaJORNADA4:
		return true
	default:
		return false
	}
}

const (
	RecCompletaPesquisadaAtualizacaoStatusAPROVADA  RecCompletaPesquisadaAtualizacaoStatus = "APROVADA"
	RecCompletaPesquisadaAtualizacaoStatusCANCELADA RecCompletaPesquisadaAtualizacaoStatus = "CANCELADA"
	RecCompletaPesquisadaAtualizacaoStatusCRIADA    RecCompletaPesquisadaAtualizacaoStatus = "CRIADA"
	RecCompletaPesquisadaAtualizacaoStatusEXPIRADA  RecCompletaPesquisadaAtualizacaoStatus = "EXPIRADA"
	RecCompletaPesquisadaAtualizacaoStatusREJEITADA RecCompletaPesquisadaAtualizacaoStatus = "REJEITADA"
)

func (e RecCompletaPesquisadaAtualizacaoStatus) Valid() bool {
	switch e {
	case RecCompletaPesquisadaAtualizacaoStatusAPROVADA:
		return true
	case RecCompletaPesquisadaAtualizacaoStatusCANCELADA:
		return true
	case RecCompletaPesquisadaAtualizacaoStatusCRIADA:
		return true
	case RecCompletaPesquisadaAtualizacaoStatusEXPIRADA:
		return true
	case RecCompletaPesquisadaAtualizacaoStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	RecCompletaPesquisadaCalendarioPeriodicidadeANUAL      RecCompletaPesquisadaCalendarioPeriodicidade = "ANUAL"
	RecCompletaPesquisadaCalendarioPeriodicidadeMENSAL     RecCompletaPesquisadaCalendarioPeriodicidade = "MENSAL"
	RecCompletaPesquisadaCalendarioPeriodicidadeSEMANAL    RecCompletaPesquisadaCalendarioPeriodicidade = "SEMANAL"
	RecCompletaPesquisadaCalendarioPeriodicidadeSEMESTRAL  RecCompletaPesquisadaCalendarioPeriodicidade = "SEMESTRAL"
	RecCompletaPesquisadaCalendarioPeriodicidadeTRIMESTRAL RecCompletaPesquisadaCalendarioPeriodicidade = "TRIMESTRAL"
)

func (e RecCompletaPesquisadaCalendarioPeriodicidade) Valid() bool {
	switch e {
	case RecCompletaPesquisadaCalendarioPeriodicidadeANUAL:
		return true
	case RecCompletaPesquisadaCalendarioPeriodicidadeMENSAL:
		return true
	case RecCompletaPesquisadaCalendarioPeriodicidadeSEMANAL:
		return true
	case RecCompletaPesquisadaCalendarioPeriodicidadeSEMESTRAL:
		return true
	case RecCompletaPesquisadaCalendarioPeriodicidadeTRIMESTRAL:
		return true
	default:
		return false
	}
}

const (
	RecCompletaPesquisadaEncerramento0RejeicaoCodigoAP13 RecCompletaPesquisadaEncerramento0RejeicaoCodigo = "AP13"
	RecCompletaPesquisadaEncerramento0RejeicaoCodigoAP14 RecCompletaPesquisadaEncerramento0RejeicaoCodigo = "AP14"
	RecCompletaPesquisadaEncerramento0RejeicaoCodigoAP15 RecCompletaPesquisadaEncerramento0RejeicaoCodigo = "AP15"
)

func (e RecCompletaPesquisadaEncerramento0RejeicaoCodigo) Valid() bool {
	switch e {
	case RecCompletaPesquisadaEncerramento0RejeicaoCodigoAP13:
		return true
	case RecCompletaPesquisadaEncerramento0RejeicaoCodigoAP14:
		return true
	case RecCompletaPesquisadaEncerramento0RejeicaoCodigoAP15:
		return true
	default:
		return false
	}
}

const (
	RecCompletaPesquisadaEncerramento1CancelamentoCodigoACCL RecCompletaPesquisadaEncerramento1CancelamentoCodigo = "ACCL"
	RecCompletaPesquisadaEncerramento1CancelamentoCodigoCPCL RecCompletaPesquisadaEncerramento1CancelamentoCodigo = "CPCL"
	RecCompletaPesquisadaEncerramento1CancelamentoCodigoDCSD RecCompletaPesquisadaEncerramento1CancelamentoCodigo = "DCSD"
	RecCompletaPesquisadaEncerramento1CancelamentoCodigoERSL RecCompletaPesquisadaEncerramento1CancelamentoCodigo = "ERSL"
	RecCompletaPesquisadaEncerramento1CancelamentoCodigoFRUD RecCompletaPesquisadaEncerramento1CancelamentoCodigo = "FRUD"
	RecCompletaPesquisadaEncerramento1CancelamentoCodigoPCFD RecCompletaPesquisadaEncerramento1CancelamentoCodigo = "PCFD"
	RecCompletaPesquisadaEncerramento1CancelamentoCodigoSLCR RecCompletaPesquisadaEncerramento1CancelamentoCodigo = "SLCR"
	RecCompletaPesquisadaEncerramento1CancelamentoCodigoSLDB RecCompletaPesquisadaEncerramento1CancelamentoCodigo = "SLDB"
)

func (e RecCompletaPesquisadaEncerramento1CancelamentoCodigo) Valid() bool {
	switch e {
	case RecCompletaPesquisadaEncerramento1CancelamentoCodigoACCL:
		return true
	case RecCompletaPesquisadaEncerramento1CancelamentoCodigoCPCL:
		return true
	case RecCompletaPesquisadaEncerramento1CancelamentoCodigoDCSD:
		return true
	case RecCompletaPesquisadaEncerramento1CancelamentoCodigoERSL:
		return true
	case RecCompletaPesquisadaEncerramento1CancelamentoCodigoFRUD:
		return true
	case RecCompletaPesquisadaEncerramento1CancelamentoCodigoPCFD:
		return true
	case RecCompletaPesquisadaEncerramento1CancelamentoCodigoSLCR:
		return true
	case RecCompletaPesquisadaEncerramento1CancelamentoCodigoSLDB:
		return true
	default:
		return false
	}
}

const (
	RecCompletaPesquisadaEncerramento1CancelamentoSolicitantePSPPAGADOR       RecCompletaPesquisadaEncerramento1CancelamentoSolicitante = "PSP_PAGADOR"
	RecCompletaPesquisadaEncerramento1CancelamentoSolicitantePSPRECEBEDOR     RecCompletaPesquisadaEncerramento1CancelamentoSolicitante = "PSP_RECEBEDOR"
	RecCompletaPesquisadaEncerramento1CancelamentoSolicitanteUSUARIOPAGADOR   RecCompletaPesquisadaEncerramento1CancelamentoSolicitante = "USUARIO_PAGADOR"
	RecCompletaPesquisadaEncerramento1CancelamentoSolicitanteUSUARIORECEBEDOR RecCompletaPesquisadaEncerramento1CancelamentoSolicitante = "USUARIO_RECEBEDOR"
)

func (e RecCompletaPesquisadaEncerramento1CancelamentoSolicitante) Valid() bool {
	switch e {
	case RecCompletaPesquisadaEncerramento1CancelamentoSolicitantePSPPAGADOR:
		return true
	case RecCompletaPesquisadaEncerramento1CancelamentoSolicitantePSPRECEBEDOR:
		return true
	case RecCompletaPesquisadaEncerramento1CancelamentoSolicitanteUSUARIOPAGADOR:
		return true
	case RecCompletaPesquisadaEncerramento1CancelamentoSolicitanteUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	RecCompletaPesquisadaPoliticaRetentativaNAOPERMITE  RecCompletaPesquisadaPoliticaRetentativa = "NAO_PERMITE"
	RecCompletaPesquisadaPoliticaRetentativaPERMITE3R7D RecCompletaPesquisadaPoliticaRetentativa = "PERMITE_3R_7D"
)

func (e RecCompletaPesquisadaPoliticaRetentativa) Valid() bool {
	switch e {
	case RecCompletaPesquisadaPoliticaRetentativaNAOPERMITE:
		return true
	case RecCompletaPesquisadaPoliticaRetentativaPERMITE3R7D:
		return true
	default:
		return false
	}
}

const (
	RecCompletaPesquisadaStatusAPROVADA  RecCompletaPesquisadaStatus = "APROVADA"
	RecCompletaPesquisadaStatusCANCELADA RecCompletaPesquisadaStatus = "CANCELADA"
	RecCompletaPesquisadaStatusCRIADA    RecCompletaPesquisadaStatus = "CRIADA"
	RecCompletaPesquisadaStatusEXPIRADA  RecCompletaPesquisadaStatus = "EXPIRADA"
	RecCompletaPesquisadaStatusREJEITADA RecCompletaPesquisadaStatus = "REJEITADA"
)

func (e RecCompletaPesquisadaStatus) Valid() bool {
	switch e {
	case RecCompletaPesquisadaStatusAPROVADA:
		return true
	case RecCompletaPesquisadaStatusCANCELADA:
		return true
	case RecCompletaPesquisadaStatusCRIADA:
		return true
	case RecCompletaPesquisadaStatusEXPIRADA:
		return true
	case RecCompletaPesquisadaStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	RecConfiguracaoPoliticaRetentativaNAOPERMITE  RecConfiguracaoPoliticaRetentativa = "NAO_PERMITE"
	RecConfiguracaoPoliticaRetentativaPERMITE3R7D RecConfiguracaoPoliticaRetentativa = "PERMITE_3R_7D"
)

func (e RecConfiguracaoPoliticaRetentativa) Valid() bool {
	switch e {
	case RecConfiguracaoPoliticaRetentativaNAOPERMITE:
		return true
	case RecConfiguracaoPoliticaRetentativaPERMITE3R7D:
		return true
	default:
		return false
	}
}

const (
	RecEncerramentoEncerramento0RejeicaoCodigoAP13 RecEncerramentoEncerramento0RejeicaoCodigo = "AP13"
	RecEncerramentoEncerramento0RejeicaoCodigoAP14 RecEncerramentoEncerramento0RejeicaoCodigo = "AP14"
	RecEncerramentoEncerramento0RejeicaoCodigoAP15 RecEncerramentoEncerramento0RejeicaoCodigo = "AP15"
)

func (e RecEncerramentoEncerramento0RejeicaoCodigo) Valid() bool {
	switch e {
	case RecEncerramentoEncerramento0RejeicaoCodigoAP13:
		return true
	case RecEncerramentoEncerramento0RejeicaoCodigoAP14:
		return true
	case RecEncerramentoEncerramento0RejeicaoCodigoAP15:
		return true
	default:
		return false
	}
}

const (
	RecEncerramentoEncerramento1CancelamentoCodigoACCL RecEncerramentoEncerramento1CancelamentoCodigo = "ACCL"
	RecEncerramentoEncerramento1CancelamentoCodigoCPCL RecEncerramentoEncerramento1CancelamentoCodigo = "CPCL"
	RecEncerramentoEncerramento1CancelamentoCodigoDCSD RecEncerramentoEncerramento1CancelamentoCodigo = "DCSD"
	RecEncerramentoEncerramento1CancelamentoCodigoERSL RecEncerramentoEncerramento1CancelamentoCodigo = "ERSL"
	RecEncerramentoEncerramento1CancelamentoCodigoFRUD RecEncerramentoEncerramento1CancelamentoCodigo = "FRUD"
	RecEncerramentoEncerramento1CancelamentoCodigoPCFD RecEncerramentoEncerramento1CancelamentoCodigo = "PCFD"
	RecEncerramentoEncerramento1CancelamentoCodigoSLCR RecEncerramentoEncerramento1CancelamentoCodigo = "SLCR"
	RecEncerramentoEncerramento1CancelamentoCodigoSLDB RecEncerramentoEncerramento1CancelamentoCodigo = "SLDB"
)

func (e RecEncerramentoEncerramento1CancelamentoCodigo) Valid() bool {
	switch e {
	case RecEncerramentoEncerramento1CancelamentoCodigoACCL:
		return true
	case RecEncerramentoEncerramento1CancelamentoCodigoCPCL:
		return true
	case RecEncerramentoEncerramento1CancelamentoCodigoDCSD:
		return true
	case RecEncerramentoEncerramento1CancelamentoCodigoERSL:
		return true
	case RecEncerramentoEncerramento1CancelamentoCodigoFRUD:
		return true
	case RecEncerramentoEncerramento1CancelamentoCodigoPCFD:
		return true
	case RecEncerramentoEncerramento1CancelamentoCodigoSLCR:
		return true
	case RecEncerramentoEncerramento1CancelamentoCodigoSLDB:
		return true
	default:
		return false
	}
}

const (
	RecEncerramentoEncerramento1CancelamentoSolicitantePSPPAGADOR       RecEncerramentoEncerramento1CancelamentoSolicitante = "PSP_PAGADOR"
	RecEncerramentoEncerramento1CancelamentoSolicitantePSPRECEBEDOR     RecEncerramentoEncerramento1CancelamentoSolicitante = "PSP_RECEBEDOR"
	RecEncerramentoEncerramento1CancelamentoSolicitanteUSUARIOPAGADOR   RecEncerramentoEncerramento1CancelamentoSolicitante = "USUARIO_PAGADOR"
	RecEncerramentoEncerramento1CancelamentoSolicitanteUSUARIORECEBEDOR RecEncerramentoEncerramento1CancelamentoSolicitante = "USUARIO_RECEBEDOR"
)

func (e RecEncerramentoEncerramento1CancelamentoSolicitante) Valid() bool {
	switch e {
	case RecEncerramentoEncerramento1CancelamentoSolicitantePSPPAGADOR:
		return true
	case RecEncerramentoEncerramento1CancelamentoSolicitantePSPRECEBEDOR:
		return true
	case RecEncerramentoEncerramento1CancelamentoSolicitanteUSUARIOPAGADOR:
		return true
	case RecEncerramentoEncerramento1CancelamentoSolicitanteUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	RecGeradaAtivacaoTipoJornadaAGUARDANDODEFINICAO RecGeradaAtivacaoTipoJornada = "AGUARDANDO_DEFINICAO"
	RecGeradaAtivacaoTipoJornadaJORNADA1            RecGeradaAtivacaoTipoJornada = "JORNADA_1"
	RecGeradaAtivacaoTipoJornadaJORNADA2            RecGeradaAtivacaoTipoJornada = "JORNADA_2"
	RecGeradaAtivacaoTipoJornadaJORNADA3            RecGeradaAtivacaoTipoJornada = "JORNADA_3"
	RecGeradaAtivacaoTipoJornadaJORNADA4            RecGeradaAtivacaoTipoJornada = "JORNADA_4"
)

func (e RecGeradaAtivacaoTipoJornada) Valid() bool {
	switch e {
	case RecGeradaAtivacaoTipoJornadaAGUARDANDODEFINICAO:
		return true
	case RecGeradaAtivacaoTipoJornadaJORNADA1:
		return true
	case RecGeradaAtivacaoTipoJornadaJORNADA2:
		return true
	case RecGeradaAtivacaoTipoJornadaJORNADA3:
		return true
	case RecGeradaAtivacaoTipoJornadaJORNADA4:
		return true
	default:
		return false
	}
}

const (
	RecGeradaAtualizacaoStatusAPROVADA  RecGeradaAtualizacaoStatus = "APROVADA"
	RecGeradaAtualizacaoStatusCANCELADA RecGeradaAtualizacaoStatus = "CANCELADA"
	RecGeradaAtualizacaoStatusCRIADA    RecGeradaAtualizacaoStatus = "CRIADA"
	RecGeradaAtualizacaoStatusEXPIRADA  RecGeradaAtualizacaoStatus = "EXPIRADA"
	RecGeradaAtualizacaoStatusREJEITADA RecGeradaAtualizacaoStatus = "REJEITADA"
)

func (e RecGeradaAtualizacaoStatus) Valid() bool {
	switch e {
	case RecGeradaAtualizacaoStatusAPROVADA:
		return true
	case RecGeradaAtualizacaoStatusCANCELADA:
		return true
	case RecGeradaAtualizacaoStatusCRIADA:
		return true
	case RecGeradaAtualizacaoStatusEXPIRADA:
		return true
	case RecGeradaAtualizacaoStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	RecGeradaCalendarioPeriodicidadeANUAL      RecGeradaCalendarioPeriodicidade = "ANUAL"
	RecGeradaCalendarioPeriodicidadeMENSAL     RecGeradaCalendarioPeriodicidade = "MENSAL"
	RecGeradaCalendarioPeriodicidadeSEMANAL    RecGeradaCalendarioPeriodicidade = "SEMANAL"
	RecGeradaCalendarioPeriodicidadeSEMESTRAL  RecGeradaCalendarioPeriodicidade = "SEMESTRAL"
	RecGeradaCalendarioPeriodicidadeTRIMESTRAL RecGeradaCalendarioPeriodicidade = "TRIMESTRAL"
)

func (e RecGeradaCalendarioPeriodicidade) Valid() bool {
	switch e {
	case RecGeradaCalendarioPeriodicidadeANUAL:
		return true
	case RecGeradaCalendarioPeriodicidadeMENSAL:
		return true
	case RecGeradaCalendarioPeriodicidadeSEMANAL:
		return true
	case RecGeradaCalendarioPeriodicidadeSEMESTRAL:
		return true
	case RecGeradaCalendarioPeriodicidadeTRIMESTRAL:
		return true
	default:
		return false
	}
}

const (
	RecGeradaEncerramento0RejeicaoCodigoAP13 RecGeradaEncerramento0RejeicaoCodigo = "AP13"
	RecGeradaEncerramento0RejeicaoCodigoAP14 RecGeradaEncerramento0RejeicaoCodigo = "AP14"
	RecGeradaEncerramento0RejeicaoCodigoAP15 RecGeradaEncerramento0RejeicaoCodigo = "AP15"
)

func (e RecGeradaEncerramento0RejeicaoCodigo) Valid() bool {
	switch e {
	case RecGeradaEncerramento0RejeicaoCodigoAP13:
		return true
	case RecGeradaEncerramento0RejeicaoCodigoAP14:
		return true
	case RecGeradaEncerramento0RejeicaoCodigoAP15:
		return true
	default:
		return false
	}
}

const (
	RecGeradaEncerramento1CancelamentoCodigoACCL RecGeradaEncerramento1CancelamentoCodigo = "ACCL"
	RecGeradaEncerramento1CancelamentoCodigoCPCL RecGeradaEncerramento1CancelamentoCodigo = "CPCL"
	RecGeradaEncerramento1CancelamentoCodigoDCSD RecGeradaEncerramento1CancelamentoCodigo = "DCSD"
	RecGeradaEncerramento1CancelamentoCodigoERSL RecGeradaEncerramento1CancelamentoCodigo = "ERSL"
	RecGeradaEncerramento1CancelamentoCodigoFRUD RecGeradaEncerramento1CancelamentoCodigo = "FRUD"
	RecGeradaEncerramento1CancelamentoCodigoPCFD RecGeradaEncerramento1CancelamentoCodigo = "PCFD"
	RecGeradaEncerramento1CancelamentoCodigoSLCR RecGeradaEncerramento1CancelamentoCodigo = "SLCR"
	RecGeradaEncerramento1CancelamentoCodigoSLDB RecGeradaEncerramento1CancelamentoCodigo = "SLDB"
)

func (e RecGeradaEncerramento1CancelamentoCodigo) Valid() bool {
	switch e {
	case RecGeradaEncerramento1CancelamentoCodigoACCL:
		return true
	case RecGeradaEncerramento1CancelamentoCodigoCPCL:
		return true
	case RecGeradaEncerramento1CancelamentoCodigoDCSD:
		return true
	case RecGeradaEncerramento1CancelamentoCodigoERSL:
		return true
	case RecGeradaEncerramento1CancelamentoCodigoFRUD:
		return true
	case RecGeradaEncerramento1CancelamentoCodigoPCFD:
		return true
	case RecGeradaEncerramento1CancelamentoCodigoSLCR:
		return true
	case RecGeradaEncerramento1CancelamentoCodigoSLDB:
		return true
	default:
		return false
	}
}

const (
	RecGeradaEncerramento1CancelamentoSolicitantePSPPAGADOR       RecGeradaEncerramento1CancelamentoSolicitante = "PSP_PAGADOR"
	RecGeradaEncerramento1CancelamentoSolicitantePSPRECEBEDOR     RecGeradaEncerramento1CancelamentoSolicitante = "PSP_RECEBEDOR"
	RecGeradaEncerramento1CancelamentoSolicitanteUSUARIOPAGADOR   RecGeradaEncerramento1CancelamentoSolicitante = "USUARIO_PAGADOR"
	RecGeradaEncerramento1CancelamentoSolicitanteUSUARIORECEBEDOR RecGeradaEncerramento1CancelamentoSolicitante = "USUARIO_RECEBEDOR"
)

func (e RecGeradaEncerramento1CancelamentoSolicitante) Valid() bool {
	switch e {
	case RecGeradaEncerramento1CancelamentoSolicitantePSPPAGADOR:
		return true
	case RecGeradaEncerramento1CancelamentoSolicitantePSPRECEBEDOR:
		return true
	case RecGeradaEncerramento1CancelamentoSolicitanteUSUARIOPAGADOR:
		return true
	case RecGeradaEncerramento1CancelamentoSolicitanteUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	RecGeradaStatusAPROVADA  RecGeradaStatus = "APROVADA"
	RecGeradaStatusCANCELADA RecGeradaStatus = "CANCELADA"
	RecGeradaStatusCRIADA    RecGeradaStatus = "CRIADA"
	RecGeradaStatusEXPIRADA  RecGeradaStatus = "EXPIRADA"
	RecGeradaStatusREJEITADA RecGeradaStatus = "REJEITADA"
)

func (e RecGeradaStatus) Valid() bool {
	switch e {
	case RecGeradaStatusAPROVADA:
		return true
	case RecGeradaStatusCANCELADA:
		return true
	case RecGeradaStatusCRIADA:
		return true
	case RecGeradaStatusEXPIRADA:
		return true
	case RecGeradaStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	RecNotificationAtivacaoTipoJornadaAGUARDANDODEFINICAO RecNotificationAtivacaoTipoJornada = "AGUARDANDO_DEFINICAO"
	RecNotificationAtivacaoTipoJornadaJORNADA1            RecNotificationAtivacaoTipoJornada = "JORNADA_1"
	RecNotificationAtivacaoTipoJornadaJORNADA2            RecNotificationAtivacaoTipoJornada = "JORNADA_2"
	RecNotificationAtivacaoTipoJornadaJORNADA3            RecNotificationAtivacaoTipoJornada = "JORNADA_3"
	RecNotificationAtivacaoTipoJornadaJORNADA4            RecNotificationAtivacaoTipoJornada = "JORNADA_4"
)

func (e RecNotificationAtivacaoTipoJornada) Valid() bool {
	switch e {
	case RecNotificationAtivacaoTipoJornadaAGUARDANDODEFINICAO:
		return true
	case RecNotificationAtivacaoTipoJornadaJORNADA1:
		return true
	case RecNotificationAtivacaoTipoJornadaJORNADA2:
		return true
	case RecNotificationAtivacaoTipoJornadaJORNADA3:
		return true
	case RecNotificationAtivacaoTipoJornadaJORNADA4:
		return true
	default:
		return false
	}
}

const (
	RecNotificationAtualizacaoStatusAPROVADA  RecNotificationAtualizacaoStatus = "APROVADA"
	RecNotificationAtualizacaoStatusCANCELADA RecNotificationAtualizacaoStatus = "CANCELADA"
	RecNotificationAtualizacaoStatusCRIADA    RecNotificationAtualizacaoStatus = "CRIADA"
	RecNotificationAtualizacaoStatusEXPIRADA  RecNotificationAtualizacaoStatus = "EXPIRADA"
	RecNotificationAtualizacaoStatusREJEITADA RecNotificationAtualizacaoStatus = "REJEITADA"
)

func (e RecNotificationAtualizacaoStatus) Valid() bool {
	switch e {
	case RecNotificationAtualizacaoStatusAPROVADA:
		return true
	case RecNotificationAtualizacaoStatusCANCELADA:
		return true
	case RecNotificationAtualizacaoStatusCRIADA:
		return true
	case RecNotificationAtualizacaoStatusEXPIRADA:
		return true
	case RecNotificationAtualizacaoStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	RecNotificationEncerramento0RejeicaoCodigoAP13 RecNotificationEncerramento0RejeicaoCodigo = "AP13"
	RecNotificationEncerramento0RejeicaoCodigoAP14 RecNotificationEncerramento0RejeicaoCodigo = "AP14"
	RecNotificationEncerramento0RejeicaoCodigoAP15 RecNotificationEncerramento0RejeicaoCodigo = "AP15"
)

func (e RecNotificationEncerramento0RejeicaoCodigo) Valid() bool {
	switch e {
	case RecNotificationEncerramento0RejeicaoCodigoAP13:
		return true
	case RecNotificationEncerramento0RejeicaoCodigoAP14:
		return true
	case RecNotificationEncerramento0RejeicaoCodigoAP15:
		return true
	default:
		return false
	}
}

const (
	RecNotificationEncerramento1CancelamentoCodigoACCL RecNotificationEncerramento1CancelamentoCodigo = "ACCL"
	RecNotificationEncerramento1CancelamentoCodigoCPCL RecNotificationEncerramento1CancelamentoCodigo = "CPCL"
	RecNotificationEncerramento1CancelamentoCodigoDCSD RecNotificationEncerramento1CancelamentoCodigo = "DCSD"
	RecNotificationEncerramento1CancelamentoCodigoERSL RecNotificationEncerramento1CancelamentoCodigo = "ERSL"
	RecNotificationEncerramento1CancelamentoCodigoFRUD RecNotificationEncerramento1CancelamentoCodigo = "FRUD"
	RecNotificationEncerramento1CancelamentoCodigoPCFD RecNotificationEncerramento1CancelamentoCodigo = "PCFD"
	RecNotificationEncerramento1CancelamentoCodigoSLCR RecNotificationEncerramento1CancelamentoCodigo = "SLCR"
	RecNotificationEncerramento1CancelamentoCodigoSLDB RecNotificationEncerramento1CancelamentoCodigo = "SLDB"
)

func (e RecNotificationEncerramento1CancelamentoCodigo) Valid() bool {
	switch e {
	case RecNotificationEncerramento1CancelamentoCodigoACCL:
		return true
	case RecNotificationEncerramento1CancelamentoCodigoCPCL:
		return true
	case RecNotificationEncerramento1CancelamentoCodigoDCSD:
		return true
	case RecNotificationEncerramento1CancelamentoCodigoERSL:
		return true
	case RecNotificationEncerramento1CancelamentoCodigoFRUD:
		return true
	case RecNotificationEncerramento1CancelamentoCodigoPCFD:
		return true
	case RecNotificationEncerramento1CancelamentoCodigoSLCR:
		return true
	case RecNotificationEncerramento1CancelamentoCodigoSLDB:
		return true
	default:
		return false
	}
}

const (
	RecNotificationEncerramento1CancelamentoSolicitantePSPPAGADOR       RecNotificationEncerramento1CancelamentoSolicitante = "PSP_PAGADOR"
	RecNotificationEncerramento1CancelamentoSolicitantePSPRECEBEDOR     RecNotificationEncerramento1CancelamentoSolicitante = "PSP_RECEBEDOR"
	RecNotificationEncerramento1CancelamentoSolicitanteUSUARIOPAGADOR   RecNotificationEncerramento1CancelamentoSolicitante = "USUARIO_PAGADOR"
	RecNotificationEncerramento1CancelamentoSolicitanteUSUARIORECEBEDOR RecNotificationEncerramento1CancelamentoSolicitante = "USUARIO_RECEBEDOR"
)

func (e RecNotificationEncerramento1CancelamentoSolicitante) Valid() bool {
	switch e {
	case RecNotificationEncerramento1CancelamentoSolicitantePSPPAGADOR:
		return true
	case RecNotificationEncerramento1CancelamentoSolicitantePSPRECEBEDOR:
		return true
	case RecNotificationEncerramento1CancelamentoSolicitanteUSUARIOPAGADOR:
		return true
	case RecNotificationEncerramento1CancelamentoSolicitanteUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	RecNotificationStatusAPROVADA  RecNotificationStatus = "APROVADA"
	RecNotificationStatusCANCELADA RecNotificationStatus = "CANCELADA"
	RecNotificationStatusCRIADA    RecNotificationStatus = "CRIADA"
	RecNotificationStatusEXPIRADA  RecNotificationStatus = "EXPIRADA"
	RecNotificationStatusREJEITADA RecNotificationStatus = "REJEITADA"
)

func (e RecNotificationStatus) Valid() bool {
	switch e {
	case RecNotificationStatusAPROVADA:
		return true
	case RecNotificationStatusCANCELADA:
		return true
	case RecNotificationStatusCRIADA:
		return true
	case RecNotificationStatusEXPIRADA:
		return true
	case RecNotificationStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	RecPayloadAtualizacaoStatusAPROVADA  RecPayloadAtualizacaoStatus = "APROVADA"
	RecPayloadAtualizacaoStatusCANCELADA RecPayloadAtualizacaoStatus = "CANCELADA"
	RecPayloadAtualizacaoStatusCRIADA    RecPayloadAtualizacaoStatus = "CRIADA"
	RecPayloadAtualizacaoStatusEXPIRADA  RecPayloadAtualizacaoStatus = "EXPIRADA"
	RecPayloadAtualizacaoStatusREJEITADA RecPayloadAtualizacaoStatus = "REJEITADA"
)

func (e RecPayloadAtualizacaoStatus) Valid() bool {
	switch e {
	case RecPayloadAtualizacaoStatusAPROVADA:
		return true
	case RecPayloadAtualizacaoStatusCANCELADA:
		return true
	case RecPayloadAtualizacaoStatusCRIADA:
		return true
	case RecPayloadAtualizacaoStatusEXPIRADA:
		return true
	case RecPayloadAtualizacaoStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	RecPayloadCalendarioPeriodicidadeANUAL      RecPayloadCalendarioPeriodicidade = "ANUAL"
	RecPayloadCalendarioPeriodicidadeMENSAL     RecPayloadCalendarioPeriodicidade = "MENSAL"
	RecPayloadCalendarioPeriodicidadeSEMANAL    RecPayloadCalendarioPeriodicidade = "SEMANAL"
	RecPayloadCalendarioPeriodicidadeSEMESTRAL  RecPayloadCalendarioPeriodicidade = "SEMESTRAL"
	RecPayloadCalendarioPeriodicidadeTRIMESTRAL RecPayloadCalendarioPeriodicidade = "TRIMESTRAL"
)

func (e RecPayloadCalendarioPeriodicidade) Valid() bool {
	switch e {
	case RecPayloadCalendarioPeriodicidadeANUAL:
		return true
	case RecPayloadCalendarioPeriodicidadeMENSAL:
		return true
	case RecPayloadCalendarioPeriodicidadeSEMANAL:
		return true
	case RecPayloadCalendarioPeriodicidadeSEMESTRAL:
		return true
	case RecPayloadCalendarioPeriodicidadeTRIMESTRAL:
		return true
	default:
		return false
	}
}

const (
	RecPayloadPoliticaRetentativaNAOPERMITE  RecPayloadPoliticaRetentativa = "NAO_PERMITE"
	RecPayloadPoliticaRetentativaPERMITE3R7D RecPayloadPoliticaRetentativa = "PERMITE_3R_7D"
)

func (e RecPayloadPoliticaRetentativa) Valid() bool {
	switch e {
	case RecPayloadPoliticaRetentativaNAOPERMITE:
		return true
	case RecPayloadPoliticaRetentativaPERMITE3R7D:
		return true
	default:
		return false
	}
}

const (
	RecRevisadaStatusCANCELADA RecRevisadaStatus = "CANCELADA"
)

func (e RecRevisadaStatus) Valid() bool {
	switch e {
	case RecRevisadaStatusCANCELADA:
		return true
	default:
		return false
	}
}

const (
	RecSolicitadaCalendarioPeriodicidadeANUAL      RecSolicitadaCalendarioPeriodicidade = "ANUAL"
	RecSolicitadaCalendarioPeriodicidadeMENSAL     RecSolicitadaCalendarioPeriodicidade = "MENSAL"
	RecSolicitadaCalendarioPeriodicidadeSEMANAL    RecSolicitadaCalendarioPeriodicidade = "SEMANAL"
	RecSolicitadaCalendarioPeriodicidadeSEMESTRAL  RecSolicitadaCalendarioPeriodicidade = "SEMESTRAL"
	RecSolicitadaCalendarioPeriodicidadeTRIMESTRAL RecSolicitadaCalendarioPeriodicidade = "TRIMESTRAL"
)

func (e RecSolicitadaCalendarioPeriodicidade) Valid() bool {
	switch e {
	case RecSolicitadaCalendarioPeriodicidadeANUAL:
		return true
	case RecSolicitadaCalendarioPeriodicidadeMENSAL:
		return true
	case RecSolicitadaCalendarioPeriodicidadeSEMANAL:
		return true
	case RecSolicitadaCalendarioPeriodicidadeSEMESTRAL:
		return true
	case RecSolicitadaCalendarioPeriodicidadeTRIMESTRAL:
		return true
	default:
		return false
	}
}

const (
	RecSolicitadaPoliticaRetentativaNAOPERMITE  RecSolicitadaPoliticaRetentativa = "NAO_PERMITE"
	RecSolicitadaPoliticaRetentativaPERMITE3R7D RecSolicitadaPoliticaRetentativa = "PERMITE_3R_7D"
)

func (e RecSolicitadaPoliticaRetentativa) Valid() bool {
	switch e {
	case RecSolicitadaPoliticaRetentativaNAOPERMITE:
		return true
	case RecSolicitadaPoliticaRetentativaPERMITE3R7D:
		return true
	default:
		return false
	}
}

const (
	RecStatusStatusAPROVADA  RecStatusStatus = "APROVADA"
	RecStatusStatusCANCELADA RecStatusStatus = "CANCELADA"
	RecStatusStatusCRIADA    RecStatusStatus = "CRIADA"
	RecStatusStatusEXPIRADA  RecStatusStatus = "EXPIRADA"
	RecStatusStatusREJEITADA RecStatusStatus = "REJEITADA"
)

func (e RecStatusStatus) Valid() bool {
	switch e {
	case RecStatusStatusAPROVADA:
		return true
	case RecStatusStatusCANCELADA:
		return true
	case RecStatusStatusCRIADA:
		return true
	case RecStatusStatusEXPIRADA:
		return true
	case RecStatusStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	SolicRecAtualizacaoAtualizacaoStatusACEITA    SolicRecAtualizacaoAtualizacaoStatus = "ACEITA"
	SolicRecAtualizacaoAtualizacaoStatusCANCELADA SolicRecAtualizacaoAtualizacaoStatus = "CANCELADA"
	SolicRecAtualizacaoAtualizacaoStatusCRIADA    SolicRecAtualizacaoAtualizacaoStatus = "CRIADA"
	SolicRecAtualizacaoAtualizacaoStatusENVIADA   SolicRecAtualizacaoAtualizacaoStatus = "ENVIADA"
	SolicRecAtualizacaoAtualizacaoStatusEXPIRADA  SolicRecAtualizacaoAtualizacaoStatus = "EXPIRADA"
	SolicRecAtualizacaoAtualizacaoStatusRECEBIDA  SolicRecAtualizacaoAtualizacaoStatus = "RECEBIDA"
	SolicRecAtualizacaoAtualizacaoStatusREJEITADA SolicRecAtualizacaoAtualizacaoStatus = "REJEITADA"
)

func (e SolicRecAtualizacaoAtualizacaoStatus) Valid() bool {
	switch e {
	case SolicRecAtualizacaoAtualizacaoStatusACEITA:
		return true
	case SolicRecAtualizacaoAtualizacaoStatusCANCELADA:
		return true
	case SolicRecAtualizacaoAtualizacaoStatusCRIADA:
		return true
	case SolicRecAtualizacaoAtualizacaoStatusENVIADA:
		return true
	case SolicRecAtualizacaoAtualizacaoStatusEXPIRADA:
		return true
	case SolicRecAtualizacaoAtualizacaoStatusRECEBIDA:
		return true
	case SolicRecAtualizacaoAtualizacaoStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	SolicRecCompletaAtualizacaoStatusACEITA    SolicRecCompletaAtualizacaoStatus = "ACEITA"
	SolicRecCompletaAtualizacaoStatusCANCELADA SolicRecCompletaAtualizacaoStatus = "CANCELADA"
	SolicRecCompletaAtualizacaoStatusCRIADA    SolicRecCompletaAtualizacaoStatus = "CRIADA"
	SolicRecCompletaAtualizacaoStatusENVIADA   SolicRecCompletaAtualizacaoStatus = "ENVIADA"
	SolicRecCompletaAtualizacaoStatusEXPIRADA  SolicRecCompletaAtualizacaoStatus = "EXPIRADA"
	SolicRecCompletaAtualizacaoStatusRECEBIDA  SolicRecCompletaAtualizacaoStatus = "RECEBIDA"
	SolicRecCompletaAtualizacaoStatusREJEITADA SolicRecCompletaAtualizacaoStatus = "REJEITADA"
)

func (e SolicRecCompletaAtualizacaoStatus) Valid() bool {
	switch e {
	case SolicRecCompletaAtualizacaoStatusACEITA:
		return true
	case SolicRecCompletaAtualizacaoStatusCANCELADA:
		return true
	case SolicRecCompletaAtualizacaoStatusCRIADA:
		return true
	case SolicRecCompletaAtualizacaoStatusENVIADA:
		return true
	case SolicRecCompletaAtualizacaoStatusEXPIRADA:
		return true
	case SolicRecCompletaAtualizacaoStatusRECEBIDA:
		return true
	case SolicRecCompletaAtualizacaoStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	SolicRecCompletaEncerramentoRejeicaoMotivoDADOSBANCARIOSINVALIDOS SolicRecCompletaEncerramentoRejeicaoMotivo = "DADOS_BANCARIOS_INVALIDOS"
)

func (e SolicRecCompletaEncerramentoRejeicaoMotivo) Valid() bool {
	switch e {
	case SolicRecCompletaEncerramentoRejeicaoMotivoDADOSBANCARIOSINVALIDOS:
		return true
	default:
		return false
	}
}

const (
	SolicRecCompletaStatusACEITA    SolicRecCompletaStatus = "ACEITA"
	SolicRecCompletaStatusCANCELADA SolicRecCompletaStatus = "CANCELADA"
	SolicRecCompletaStatusCRIADA    SolicRecCompletaStatus = "CRIADA"
	SolicRecCompletaStatusENVIADA   SolicRecCompletaStatus = "ENVIADA"
	SolicRecCompletaStatusEXPIRADA  SolicRecCompletaStatus = "EXPIRADA"
	SolicRecCompletaStatusRECEBIDA  SolicRecCompletaStatus = "RECEBIDA"
	SolicRecCompletaStatusREJEITADA SolicRecCompletaStatus = "REJEITADA"
)

func (e SolicRecCompletaStatus) Valid() bool {
	switch e {
	case SolicRecCompletaStatusACEITA:
		return true
	case SolicRecCompletaStatusCANCELADA:
		return true
	case SolicRecCompletaStatusCRIADA:
		return true
	case SolicRecCompletaStatusENVIADA:
		return true
	case SolicRecCompletaStatusEXPIRADA:
		return true
	case SolicRecCompletaStatusRECEBIDA:
		return true
	case SolicRecCompletaStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	SolicRecEncerramentoEncerramentoRejeicaoMotivoDADOSBANCARIOSINVALIDOS SolicRecEncerramentoEncerramentoRejeicaoMotivo = "DADOS_BANCARIOS_INVALIDOS"
)

func (e SolicRecEncerramentoEncerramentoRejeicaoMotivo) Valid() bool {
	switch e {
	case SolicRecEncerramentoEncerramentoRejeicaoMotivoDADOSBANCARIOSINVALIDOS:
		return true
	default:
		return false
	}
}

const (
	SolicRecRevisadaStatusCANCELADA SolicRecRevisadaStatus = "CANCELADA"
)

func (e SolicRecRevisadaStatus) Valid() bool {
	switch e {
	case SolicRecRevisadaStatusCANCELADA:
		return true
	default:
		return false
	}
}

const (
	SolicRecStatusStatusACEITA    SolicRecStatusStatus = "ACEITA"
	SolicRecStatusStatusCANCELADA SolicRecStatusStatus = "CANCELADA"
	SolicRecStatusStatusCRIADA    SolicRecStatusStatus = "CRIADA"
	SolicRecStatusStatusENVIADA   SolicRecStatusStatus = "ENVIADA"
	SolicRecStatusStatusEXPIRADA  SolicRecStatusStatus = "EXPIRADA"
	SolicRecStatusStatusRECEBIDA  SolicRecStatusStatus = "RECEBIDA"
	SolicRecStatusStatusREJEITADA SolicRecStatusStatus = "REJEITADA"
)

func (e SolicRecStatusStatus) Valid() bool {
	switch e {
	case SolicRecStatusStatusACEITA:
		return true
	case SolicRecStatusStatusCANCELADA:
		return true
	case SolicRecStatusStatusCRIADA:
		return true
	case SolicRecStatusStatusENVIADA:
		return true
	case SolicRecStatusStatusEXPIRADA:
		return true
	case SolicRecStatusStatusRECEBIDA:
		return true
	case SolicRecStatusStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	LoteCobVBodyRevisadoCobsvStatusREMOVIDAPELOUSUARIORECEBEDOR LoteCobVBodyRevisadoCobsvStatus = "REMOVIDA_PELO_USUARIO_RECEBEDOR"
)

func (e LoteCobVBodyRevisadoCobsvStatus) Valid() bool {
	switch e {
	case LoteCobVBodyRevisadoCobsvStatusREMOVIDAPELOUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatusATIVA     PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatus = "ATIVA"
	PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatusCANCELADA PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatus = "CANCELADA"
	PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatusCONCLUIDA PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatus = "CONCLUIDA"
	PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatusCRIADA    PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatus = "CRIADA"
	PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatusEXPIRADA  PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatus = "EXPIRADA"
	PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatusREJEITADA PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatus = "REJEITADA"
)

func (e PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatus) Valid() bool {
	switch e {
	case PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatusATIVA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatusCANCELADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatusCONCLUIDA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatusCRIADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatusEXPIRADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoACCT PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigo = "ACCT"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoBLCK PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigo = "BLCK"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoCCLD PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigo = "CCLD"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoFAIL PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigo = "FAIL"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoOTHR PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigo = "OTHR"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoSLBD PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigo = "SLBD"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoSLCR PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigo = "SLCR"
)

func (e PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigo) Valid() bool {
	switch e {
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoACCT:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoBLCK:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoCCLD:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoFAIL:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoOTHR:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoSLBD:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigoSLCR:
		return true
	default:
		return false
	}
}

const (
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitantePSPPAGADOR       PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitante = "PSP_PAGADOR"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitantePSPRECEBEDOR     PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitante = "PSP_RECEBEDOR"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitanteUSUARIOPAGADOR   PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitante = "USUARIO_PAGADOR"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitanteUSUARIORECEBEDOR PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitante = "USUARIO_RECEBEDOR"
)

func (e PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitante) Valid() bool {
	switch e {
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitantePSPPAGADOR:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitantePSPRECEBEDOR:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitanteUSUARIOPAGADOR:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitanteUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

const (
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoAB10 PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "AB10"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoAC05 PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "AC05"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoAC06 PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "AC06"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoAM02 PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "AM02"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoAM09 PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "AM09"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoDENC PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "DENC"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoDS27 PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "DS27"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoDTED PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "DTED"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoDTNT PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "DTNT"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoFBRD PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "FBRD"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoIRNT PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "IRNT"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoMIDI PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "MIDI"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoMSUC PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "MSUC"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoNIEC PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "NIEC"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoNIPA PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "NIPA"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoNITX PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "NITX"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoQUNT PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "QUNT"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoRC09 PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "RC09"
	PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoUDEI PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo = "UDEI"
)

func (e PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo) Valid() bool {
	switch e {
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoAB10:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoAC05:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoAC06:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoAM02:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoAM09:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoDENC:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoDS27:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoDTED:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoDTNT:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoFBRD:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoIRNT:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoMIDI:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoMSUC:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoNIEC:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoNIPA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoNITX:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoQUNT:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoRC09:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigoUDEI:
		return true
	default:
		return false
	}
}

const (
	PostCobrTxidRetentativaData201JSONResponseBodyPoliticaRetentativaNAOPERMITE  PostCobrTxidRetentativaData201JSONResponseBodyPoliticaRetentativa = "NAO_PERMITE"
	PostCobrTxidRetentativaData201JSONResponseBodyPoliticaRetentativaPERMITE3R7D PostCobrTxidRetentativaData201JSONResponseBodyPoliticaRetentativa = "PERMITE_3R_7D"
)

func (e PostCobrTxidRetentativaData201JSONResponseBodyPoliticaRetentativa) Valid() bool {
	switch e {
	case PostCobrTxidRetentativaData201JSONResponseBodyPoliticaRetentativaNAOPERMITE:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyPoliticaRetentativaPERMITE3R7D:
		return true
	default:
		return false
	}
}

const (
	PostCobrTxidRetentativaData201JSONResponseBodyStatusATIVA     PostCobrTxidRetentativaData201JSONResponseBodyStatus = "ATIVA"
	PostCobrTxidRetentativaData201JSONResponseBodyStatusCANCELADA PostCobrTxidRetentativaData201JSONResponseBodyStatus = "CANCELADA"
	PostCobrTxidRetentativaData201JSONResponseBodyStatusCONCLUIDA PostCobrTxidRetentativaData201JSONResponseBodyStatus = "CONCLUIDA"
	PostCobrTxidRetentativaData201JSONResponseBodyStatusCRIADA    PostCobrTxidRetentativaData201JSONResponseBodyStatus = "CRIADA"
	PostCobrTxidRetentativaData201JSONResponseBodyStatusEXPIRADA  PostCobrTxidRetentativaData201JSONResponseBodyStatus = "EXPIRADA"
	PostCobrTxidRetentativaData201JSONResponseBodyStatusREJEITADA PostCobrTxidRetentativaData201JSONResponseBodyStatus = "REJEITADA"
)

func (e PostCobrTxidRetentativaData201JSONResponseBodyStatus) Valid() bool {
	switch e {
	case PostCobrTxidRetentativaData201JSONResponseBodyStatusATIVA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyStatusCANCELADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyStatusCONCLUIDA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyStatusCRIADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyStatusEXPIRADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyStatusREJEITADA:
		return true
	default:
		return false
	}
}

const (
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatusAGENDADA   PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatus = "AGENDADA"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatusCANCELADA  PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatus = "CANCELADA"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatusEXPIRADA   PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatus = "EXPIRADA"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatusPAGA       PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatus = "PAGA"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatusREJEITADA  PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatus = "REJEITADA"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatusSOLICITADA PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatus = "SOLICITADA"
)

func (e PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatus) Valid() bool {
	switch e {
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatusAGENDADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatusCANCELADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatusEXPIRADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatusPAGA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatusREJEITADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatusSOLICITADA:
		return true
	default:
		return false
	}
}

const (
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoAB10 PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "AB10"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoAC05 PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "AC05"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoAC06 PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "AC06"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoAM02 PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "AM02"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoAM09 PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "AM09"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoDENC PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "DENC"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoDS27 PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "DS27"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoDTED PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "DTED"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoDTNT PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "DTNT"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoFBRD PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "FBRD"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoIRNT PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "IRNT"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoMIDI PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "MIDI"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoMSUC PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "MSUC"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoNIEC PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "NIEC"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoNIPA PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "NIPA"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoNITX PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "NITX"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoQUNT PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "QUNT"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoRC09 PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "RC09"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoUDEI PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo = "UDEI"
)

func (e PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo) Valid() bool {
	switch e {
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoAB10:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoAC05:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoAC06:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoAM02:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoAM09:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoDENC:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoDS27:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoDTED:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoDTNT:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoFBRD:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoIRNT:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoMIDI:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoMSUC:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoNIEC:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoNIPA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoNITX:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoQUNT:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoRC09:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigoUDEI:
		return true
	default:
		return false
	}
}

const (
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatusAGENDADA   PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatus = "AGENDADA"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatusCANCELADA  PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatus = "CANCELADA"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatusEXPIRADA   PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatus = "EXPIRADA"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatusPAGA       PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatus = "PAGA"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatusREJEITADA  PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatus = "REJEITADA"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatusSOLICITADA PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatus = "SOLICITADA"
)

func (e PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatus) Valid() bool {
	switch e {
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatusAGENDADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatusCANCELADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatusEXPIRADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatusPAGA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatusREJEITADA:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatusSOLICITADA:
		return true
	default:
		return false
	}
}

const (
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasTipoAGND PostCobrTxidRetentativaData201JSONResponseBodyTentativasTipo = "AGND"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasTipoNTAG PostCobrTxidRetentativaData201JSONResponseBodyTentativasTipo = "NTAG"
	PostCobrTxidRetentativaData201JSONResponseBodyTentativasTipoRIFL PostCobrTxidRetentativaData201JSONResponseBodyTentativasTipo = "RIFL"
)

func (e PostCobrTxidRetentativaData201JSONResponseBodyTentativasTipo) Valid() bool {
	switch e {
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasTipoAGND:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasTipoNTAG:
		return true
	case PostCobrTxidRetentativaData201JSONResponseBodyTentativasTipoRIFL:
		return true
	default:
		return false
	}
}

const (
	GetLocParamsTipoCobCob  GetLocParamsTipoCob = "cob"
	GetLocParamsTipoCobCobv GetLocParamsTipoCob = "cobv"
)

func (e GetLocParamsTipoCob) Valid() bool {
	switch e {
	case GetLocParamsTipoCobCob:
		return true
	case GetLocParamsTipoCobCobv:
		return true
	default:
		return false
	}
}

const (
	PatchLotecobvIdJSONBodyCobsvStatusREMOVIDAPELOUSUARIORECEBEDOR PatchLotecobvIdJSONBodyCobsvStatus = "REMOVIDA_PELO_USUARIO_RECEBEDOR"
)

func (e PatchLotecobvIdJSONBodyCobsvStatus) Valid() bool {
	switch e {
	case PatchLotecobvIdJSONBodyCobsvStatusREMOVIDAPELOUSUARIORECEBEDOR:
		return true
	default:
		return false
	}
}

type CNPJ struct {
	Cnpj string `json:"cnpj"`
}
type CPF struct {
	Cpf string `json:"cpf"`
}
type CobApresentacao struct {
	Apresentacao time.Time `json:"apresentacao"`
}
type CobBase struct {
	Chave          *string `json:"chave,omitempty"`
	InfoAdicionais *[]struct {
		Nome  string `json:"nome"`
		Valor string `json:"valor"`
	} `json:"infoAdicionais,omitempty"`
	SolicitacaoPagador *string `json:"solicitacaoPagador,omitempty"`
}
type CobBaseCopiaCola struct {
	Chave          *string `json:"chave,omitempty"`
	InfoAdicionais *[]struct {
		Nome  string `json:"nome"`
		Valor string `json:"valor"`
	} `json:"infoAdicionais,omitempty"`
	PixCopiaECola      *string `json:"pixCopiaECola,omitempty"`
	SolicitacaoPagador *string `json:"solicitacaoPagador,omitempty"`
}
type CobCompleta struct {
	Calendario *struct {
		Criacao   time.Time `json:"criacao"`
		Expiracao int32     `json:"expiracao"`
	} `json:"calendario,omitempty"`
	Chave          *string              `json:"chave,omitempty"`
	Devedor        *CobCompleta_Devedor `json:"devedor,omitempty"`
	InfoAdicionais *[]struct {
		Nome  string `json:"nome"`
		Valor string `json:"valor"`
	} `json:"infoAdicionais,omitempty"`
	Loc *struct {
		Criacao  *time.Time            `json:"criacao,omitempty"`
		Id       *PayloadLocationId    `json:"id,omitempty"`
		Location *string               `json:"location,omitempty"`
		TipoCob  CobCompletaLocTipoCob `json:"tipoCob"`
	} `json:"loc,omitempty"`
	Location *string `json:"location,omitempty"`
	Pix      *[]struct {
		Chave            *string                           `json:"chave,omitempty"`
		ComponentesValor *CobCompleta_Pix_ComponentesValor `json:"componentesValor,omitempty"`
		Devolucoes       *[]Devolucao                      `json:"devolucoes,omitempty"`
		EndToEndId       EndToEndId                        `json:"endToEndId"`
		Horario          time.Time                         `json:"horario"`
		InfoPagador      *string                           `json:"infoPagador,omitempty"`
		Txid             *string                           `json:"txid,omitempty"`
		Valor            string                            `json:"valor"`
	} `json:"pix,omitempty"`
	PixCopiaECola      *string   `json:"pixCopiaECola,omitempty"`
	Revisao            *Revisao  `json:"revisao,omitempty"`
	SolicitacaoPagador *string   `json:"solicitacaoPagador,omitempty"`
	Status             CobStatus `json:"status"`
	Txid               *TxId     `json:"txid,omitempty"`
	Valor              *struct {
		ModalidadeAlteracao *int32                      `json:"modalidadeAlteracao,omitempty"`
		Original            string                      `json:"original"`
		Retirada            *CobCompleta_Valor_Retirada `json:"retirada,omitempty"`
	} `json:"valor,omitempty"`
}
type CobCompleta_Devedor struct{ union json.RawMessage }
type CobCompletaLocTipoCob string
type CobCompleta_Pix_ComponentesValor struct{ union json.RawMessage }
type CobCompletaValorRetirada0 struct {
	Saque *struct {
		ModalidadeAgente          CobCompletaValorRetirada0SaqueModalidadeAgente `json:"modalidadeAgente"`
		ModalidadeAlteracao       *int32                                         `json:"modalidadeAlteracao,omitempty"`
		PrestadorDoServicoDeSaque string                                         `json:"prestadorDoServicoDeSaque"`
		Valor                     string                                         `json:"valor"`
	} `json:"saque,omitempty"`
}
type CobCompletaValorRetirada0SaqueModalidadeAgente string
type CobCompletaValorRetirada1 struct {
	Troco *struct {
		ModalidadeAgente          CobCompletaValorRetirada1TrocoModalidadeAgente `json:"modalidadeAgente"`
		ModalidadeAlteracao       *int32                                         `json:"modalidadeAlteracao,omitempty"`
		PrestadorDoServicoDeSaque string                                         `json:"prestadorDoServicoDeSaque"`
		Valor                     string                                         `json:"valor"`
	} `json:"troco,omitempty"`
}
type CobCompletaValorRetirada1TrocoModalidadeAgente string
type CobCompleta_Valor_Retirada struct{ union json.RawMessage }
type CobCriacao struct {
	Criacao time.Time `json:"criacao"`
}
type CobDataDeVencimento struct {
	DataDeVencimento       openapi_types.Date `json:"dataDeVencimento"`
	ValidadeAposVencimento *int32             `json:"validadeAposVencimento,omitempty"`
}
type CobExpiracao struct {
	Expiracao *int32 `json:"expiracao,omitempty"`
}
type CobGerada struct {
	Calendario struct {
		Criacao   time.Time `json:"criacao"`
		Expiracao int32     `json:"expiracao"`
	} `json:"calendario"`
	Chave          string             `json:"chave"`
	Devedor        *CobGerada_Devedor `json:"devedor,omitempty"`
	InfoAdicionais *[]struct {
		Nome  string `json:"nome"`
		Valor string `json:"valor"`
	} `json:"infoAdicionais,omitempty"`
	Loc *struct {
		Criacao  *time.Time          `json:"criacao,omitempty"`
		Id       *PayloadLocationId  `json:"id,omitempty"`
		Location *string             `json:"location,omitempty"`
		TipoCob  CobGeradaLocTipoCob `json:"tipoCob"`
	} `json:"loc,omitempty"`
	Location           *string   `json:"location,omitempty"`
	PixCopiaECola      *string   `json:"pixCopiaECola,omitempty"`
	Revisao            *Revisao  `json:"revisao,omitempty"`
	SolicitacaoPagador *string   `json:"solicitacaoPagador,omitempty"`
	Status             CobStatus `json:"status"`
	Txid               TxId      `json:"txid"`
	Valor              struct {
		ModalidadeAlteracao *int32                    `json:"modalidadeAlteracao,omitempty"`
		Original            string                    `json:"original"`
		Retirada            *CobGerada_Valor_Retirada `json:"retirada,omitempty"`
	} `json:"valor"`
}
type CobGerada_Devedor struct{ union json.RawMessage }
type CobGeradaLocTipoCob string
type CobGeradaValorRetirada0 struct {
	Saque *struct {
		ModalidadeAgente          CobGeradaValorRetirada0SaqueModalidadeAgente `json:"modalidadeAgente"`
		ModalidadeAlteracao       *int32                                       `json:"modalidadeAlteracao,omitempty"`
		PrestadorDoServicoDeSaque string                                       `json:"prestadorDoServicoDeSaque"`
		Valor                     string                                       `json:"valor"`
	} `json:"saque,omitempty"`
}
type CobGeradaValorRetirada0SaqueModalidadeAgente string
type CobGeradaValorRetirada1 struct {
	Troco *struct {
		ModalidadeAgente          CobGeradaValorRetirada1TrocoModalidadeAgente `json:"modalidadeAgente"`
		ModalidadeAlteracao       *int32                                       `json:"modalidadeAlteracao,omitempty"`
		PrestadorDoServicoDeSaque string                                       `json:"prestadorDoServicoDeSaque"`
		Valor                     string                                       `json:"valor"`
	} `json:"troco,omitempty"`
}
type CobGeradaValorRetirada1TrocoModalidadeAgente string
type CobGerada_Valor_Retirada struct{ union json.RawMessage }
type CobPayload struct {
	Calendario struct {
		Apresentacao time.Time `json:"apresentacao"`
		Criacao      time.Time `json:"criacao"`
		Expiracao    int32     `json:"expiracao"`
	} `json:"calendario"`
	Chave          string              `json:"chave"`
	Devedor        *CobPayload_Devedor `json:"devedor,omitempty"`
	InfoAdicionais *[]struct {
		Nome  string `json:"nome"`
		Valor string `json:"valor"`
	} `json:"infoAdicionais,omitempty"`
	Revisao            *Revisao        `json:"revisao,omitempty"`
	SolicitacaoPagador *string         `json:"solicitacaoPagador,omitempty"`
	Status             CobStatus       `json:"status"`
	Txid               TxId            `json:"txid"`
	Valor              CobPayloadValor `json:"valor"`
}
type CobPayload_Devedor struct{ union json.RawMessage }
type CobPayloadValor struct {
	ModalidadeAlteracao *int32                    `json:"modalidadeAlteracao,omitempty"`
	Original            string                    `json:"original"`
	Retirada            *CobPayloadValor_Retirada `json:"retirada,omitempty"`
}
type CobPayloadValorRetirada0 struct {
	Saque *struct {
		ModalidadeAgente          CobPayloadValorRetirada0SaqueModalidadeAgente `json:"modalidadeAgente"`
		ModalidadeAlteracao       *int32                                        `json:"modalidadeAlteracao,omitempty"`
		PrestadorDoServicoDeSaque string                                        `json:"prestadorDoServicoDeSaque"`
		Valor                     string                                        `json:"valor"`
	} `json:"saque,omitempty"`
}
type CobPayloadValorRetirada0SaqueModalidadeAgente string
type CobPayloadValorRetirada1 struct {
	Troco *struct {
		ModalidadeAgente          CobPayloadValorRetirada1TrocoModalidadeAgente `json:"modalidadeAgente"`
		ModalidadeAlteracao       *int32                                        `json:"modalidadeAlteracao,omitempty"`
		PrestadorDoServicoDeSaque string                                        `json:"prestadorDoServicoDeSaque"`
		Valor                     string                                        `json:"valor"`
	} `json:"troco,omitempty"`
}
type CobPayloadValorRetirada1TrocoModalidadeAgente string
type CobPayloadValor_Retirada struct{ union json.RawMessage }
type CobRAtualizacao struct {
	Atualizacao []struct {
		Data   time.Time                        `json:"data"`
		Status CobRAtualizacaoAtualizacaoStatus `json:"status"`
	} `json:"atualizacao"`
	Encerramento *CobRAtualizacao_Encerramento `json:"encerramento,omitempty"`
}
type CobRAtualizacaoAtualizacaoStatus string
type CobRAtualizacaoEncerramento0 struct {
	Cancelamento *struct {
		Codigo      CobRAtualizacaoEncerramento0CancelamentoCodigo      `json:"codigo"`
		Descricao   string                                              `json:"descricao"`
		Solicitante CobRAtualizacaoEncerramento0CancelamentoSolicitante `json:"solicitante"`
	} `json:"cancelamento,omitempty"`
}
type CobRAtualizacaoEncerramento0CancelamentoCodigo string
type CobRAtualizacaoEncerramento0CancelamentoSolicitante string
type CobRAtualizacaoEncerramento1 struct {
	Rejeicao *struct {
		Codigo    CobRAtualizacaoEncerramento1RejeicaoCodigo `json:"codigo"`
		Descricao string                                     `json:"descricao"`
	} `json:"rejeicao,omitempty"`
}
type CobRAtualizacaoEncerramento1RejeicaoCodigo string
type CobRAtualizacao_Encerramento struct{ union json.RawMessage }
type CobRBase struct {
	AjusteDiaUtil bool `json:"ajusteDiaUtil"`
	Calendario    *struct {
		DataDeVencimento openapi_types.Date `json:"dataDeVencimento"`
	} `json:"calendario,omitempty"`
	InfoAdicional *string                  `json:"infoAdicional,omitempty"`
	Recebedor     *DadosBancariosRecebedor `json:"recebedor,omitempty"`
	Valor         *struct {
		Original string `json:"original"`
	} `json:"valor,omitempty"`
}
type CobRCompleta struct {
	AjusteDiaUtil bool `json:"ajusteDiaUtil"`
	Atualizacao   []struct {
		Data   time.Time                     `json:"data"`
		Status CobRCompletaAtualizacaoStatus `json:"status"`
	} `json:"atualizacao"`
	Calendario struct {
		Criacao openapi_types.Date `json:"criacao"`
	} `json:"calendario"`
	Devedor *struct {
		Cep        *string `json:"cep,omitempty"`
		Cidade     *string `json:"cidade,omitempty"`
		Email      *string `json:"email,omitempty"`
		Logradouro *string `json:"logradouro,omitempty"`
		Uf         *string `json:"uf,omitempty"`
	} `json:"devedor,omitempty"`
	Encerramento  *CobRCompleta_Encerramento `json:"encerramento,omitempty"`
	IdRec         RecId                      `json:"idRec"`
	InfoAdicional *string                    `json:"infoAdicional,omitempty"`
	Pix           *[]struct {
		ComponentesValor *CobRCompleta_Pix_ComponentesValor `json:"componentesValor,omitempty"`
		Devolucoes       *[]DevolucaoPixAutomatico          `json:"devolucoes,omitempty"`
		EndToEndId       EndToEndId                         `json:"endToEndId"`
		Horario          time.Time                          `json:"horario"`
		InfoPagador      *string                            `json:"infoPagador,omitempty"`
		Txid             string                             `json:"txid"`
		Valor            string                             `json:"valor"`
	} `json:"pix,omitempty"`
	PoliticaRetentativa CobRCompletaPoliticaRetentativa `json:"politicaRetentativa"`
	Recebedor           DadosBancariosRecebedor         `json:"recebedor"`
	Status              CobRCompletaStatus              `json:"status"`
	Tentativas          *[]struct {
		Atualizacao []struct {
			Data   time.Time                               `json:"data"`
			Status CobRCompletaTentativasAtualizacaoStatus `json:"status"`
		} `json:"atualizacao"`
		DataLiquidacao openapi_types.Date `json:"dataLiquidacao"`
		EndToEndId     EndToEndId         `json:"endToEndId"`
		Rejeicao       *struct {
			Codigo    CobRCompletaTentativasRejeicaoCodigo `json:"codigo"`
			Descricao string                               `json:"descricao"`
		} `json:"rejeicao,omitempty"`
		Status CobRCompletaTentativasStatus `json:"status"`
		Tipo   CobRCompletaTentativasTipo   `json:"tipo"`
	} `json:"tentativas,omitempty"`
	Txid  TxId `json:"txid"`
	Valor struct {
		Original string `json:"original"`
	} `json:"valor"`
}
type CobRCompletaAtualizacaoStatus string
type CobRCompletaEncerramento0 struct {
	Cancelamento *struct {
		Codigo      CobRCompletaEncerramento0CancelamentoCodigo      `json:"codigo"`
		Descricao   string                                           `json:"descricao"`
		Solicitante CobRCompletaEncerramento0CancelamentoSolicitante `json:"solicitante"`
	} `json:"cancelamento,omitempty"`
}
type CobRCompletaEncerramento0CancelamentoCodigo string
type CobRCompletaEncerramento0CancelamentoSolicitante string
type CobRCompletaEncerramento1 struct {
	Rejeicao *struct {
		Codigo    CobRCompletaEncerramento1RejeicaoCodigo `json:"codigo"`
		Descricao string                                  `json:"descricao"`
	} `json:"rejeicao,omitempty"`
}
type CobRCompletaEncerramento1RejeicaoCodigo string
type CobRCompleta_Encerramento struct{ union json.RawMessage }
type CobRCompleta_Pix_ComponentesValor struct{ union json.RawMessage }
type CobRCompletaPoliticaRetentativa string
type CobRCompletaStatus string
type CobRCompletaTentativasAtualizacaoStatus string
type CobRCompletaTentativasRejeicaoCodigo string
type CobRCompletaTentativasStatus string
type CobRCompletaTentativasTipo string
type CobRConfiguracao struct {
	PoliticaRetentativa CobRConfiguracaoPoliticaRetentativa `json:"politicaRetentativa"`
}
type CobRConfiguracaoPoliticaRetentativa string
type CobRGerada struct {
	AjusteDiaUtil bool `json:"ajusteDiaUtil"`
	Calendario    struct {
		Criacao openapi_types.Date `json:"criacao"`
	} `json:"calendario"`
	Devedor *struct {
		Cep        *string `json:"cep,omitempty"`
		Cidade     *string `json:"cidade,omitempty"`
		Email      *string `json:"email,omitempty"`
		Logradouro *string `json:"logradouro,omitempty"`
		Uf         *string `json:"uf,omitempty"`
	} `json:"devedor,omitempty"`
	IdRec         RecId                     `json:"idRec"`
	InfoAdicional *string                   `json:"infoAdicional,omitempty"`
	Recebedor     PessoaJuridicaRecorrencia `json:"recebedor"`
	Status        CobRGeradaStatus          `json:"status"`
	Txid          TxId                      `json:"txid"`
	Valor         struct {
		Original string `json:"original"`
	} `json:"valor"`
}
type CobRGeradaStatus string
type CobRNotification struct {
	Atualizacao []struct {
		Data   time.Time                         `json:"data"`
		Status CobRNotificationAtualizacaoStatus `json:"status"`
	} `json:"atualizacao"`
	Encerramento *CobRNotification_Encerramento `json:"encerramento,omitempty"`
	IdRec        RecId                          `json:"idRec"`
	Pix          *[]struct {
		ComponentesValor *CobRNotification_Pix_ComponentesValor `json:"componentesValor,omitempty"`
		Devolucoes       *[]DevolucaoPixAutomatico              `json:"devolucoes,omitempty"`
		EndToEndId       EndToEndId                             `json:"endToEndId"`
		Horario          time.Time                              `json:"horario"`
		InfoPagador      *string                                `json:"infoPagador,omitempty"`
		Txid             string                                 `json:"txid"`
		Valor            string                                 `json:"valor"`
	} `json:"pix,omitempty"`
	Status     CobRNotificationStatus `json:"status"`
	Tentativas *[]struct {
		Atualizacao []struct {
			Data   time.Time                                   `json:"data"`
			Status CobRNotificationTentativasAtualizacaoStatus `json:"status"`
		} `json:"atualizacao"`
		DataLiquidacao openapi_types.Date `json:"dataLiquidacao"`
		EndToEndId     EndToEndId         `json:"endToEndId"`
		Rejeicao       *struct {
			Codigo    CobRNotificationTentativasRejeicaoCodigo `json:"codigo"`
			Descricao string                                   `json:"descricao"`
		} `json:"rejeicao,omitempty"`
		Status CobRNotificationTentativasStatus `json:"status"`
		Tipo   CobRNotificationTentativasTipo   `json:"tipo"`
	} `json:"tentativas,omitempty"`
	Txid TxId `json:"txid"`
}
type CobRNotificationAtualizacaoStatus string
type CobRNotificationEncerramento0 struct {
	Cancelamento *struct {
		Codigo      CobRNotificationEncerramento0CancelamentoCodigo      `json:"codigo"`
		Descricao   string                                               `json:"descricao"`
		Solicitante CobRNotificationEncerramento0CancelamentoSolicitante `json:"solicitante"`
	} `json:"cancelamento,omitempty"`
}
type CobRNotificationEncerramento0CancelamentoCodigo string
type CobRNotificationEncerramento0CancelamentoSolicitante string
type CobRNotificationEncerramento1 struct {
	Rejeicao *struct {
		Codigo    CobRNotificationEncerramento1RejeicaoCodigo `json:"codigo"`
		Descricao string                                      `json:"descricao"`
	} `json:"rejeicao,omitempty"`
}
type CobRNotificationEncerramento1RejeicaoCodigo string
type CobRNotification_Encerramento struct{ union json.RawMessage }
type CobRNotification_Pix_ComponentesValor struct{ union json.RawMessage }
type CobRNotificationStatus string
type CobRNotificationTentativasAtualizacaoStatus string
type CobRNotificationTentativasRejeicaoCodigo string
type CobRNotificationTentativasStatus string
type CobRNotificationTentativasTipo string
type CobRRevisada = CobRStatusRevisada
type CobRSolicitada struct {
	AjusteDiaUtil bool `json:"ajusteDiaUtil"`
	Calendario    struct {
		DataDeVencimento openapi_types.Date `json:"dataDeVencimento"`
	} `json:"calendario"`
	Devedor *struct {
		Cep        *string `json:"cep,omitempty"`
		Cidade     *string `json:"cidade,omitempty"`
		Email      *string `json:"email,omitempty"`
		Logradouro *string `json:"logradouro,omitempty"`
		Uf         *string `json:"uf,omitempty"`
	} `json:"devedor,omitempty"`
	IdRec         RecId                   `json:"idRec"`
	InfoAdicional *string                 `json:"infoAdicional,omitempty"`
	Recebedor     DadosBancariosRecebedor `json:"recebedor"`
	Valor         struct {
		Original string `json:"original"`
	} `json:"valor"`
}
type CobRStatus struct {
	Status *CobRStatusStatus `json:"status,omitempty"`
}
type CobRStatusStatus string
type CobRStatusRevisada struct {
	Status *CobRStatusRevisadaStatus `json:"status,omitempty"`
}
type CobRStatusRevisadaStatus string
type CobRTentativas struct {
	Tentativas *[]struct {
		Atualizacao []struct {
			Data   time.Time                                 `json:"data"`
			Status CobRTentativasTentativasAtualizacaoStatus `json:"status"`
		} `json:"atualizacao"`
		DataLiquidacao openapi_types.Date `json:"dataLiquidacao"`
		EndToEndId     EndToEndId         `json:"endToEndId"`
		Rejeicao       *struct {
			Codigo    CobRTentativasTentativasRejeicaoCodigo `json:"codigo"`
			Descricao string                                 `json:"descricao"`
		} `json:"rejeicao,omitempty"`
		Status CobRTentativasTentativasStatus `json:"status"`
		Tipo   CobRTentativasTentativasTipo   `json:"tipo"`
	} `json:"tentativas,omitempty"`
}
type CobRTentativasTentativasAtualizacaoStatus string
type CobRTentativasTentativasRejeicaoCodigo string
type CobRTentativasTentativasStatus string
type CobRTentativasTentativasTipo string
type CobRevisada struct {
	Calendario     *CobExpiracao        `json:"calendario,omitempty"`
	Chave          *string              `json:"chave,omitempty"`
	Devedor        *CobRevisada_Devedor `json:"devedor,omitempty"`
	InfoAdicionais *[]struct {
		Nome  string `json:"nome"`
		Valor string `json:"valor"`
	} `json:"infoAdicionais,omitempty"`
	Loc                *PayloadLocationCob `json:"loc,omitempty"`
	SolicitacaoPagador *string             `json:"solicitacaoPagador,omitempty"`
	Status             *CobRevisadaStatus  `json:"status,omitempty"`
	Valor              *CobValor           `json:"valor,omitempty"`
}
type CobRevisada_Devedor struct{ union json.RawMessage }
type CobRevisadaStatus string
type CobSolicitada struct {
	Calendario     CobExpiracao           `json:"calendario"`
	Chave          string                 `json:"chave"`
	Devedor        *CobSolicitada_Devedor `json:"devedor,omitempty"`
	InfoAdicionais *[]struct {
		Nome  string `json:"nome"`
		Valor string `json:"valor"`
	} `json:"infoAdicionais,omitempty"`
	Loc                *PayloadLocationCob `json:"loc,omitempty"`
	SolicitacaoPagador *string             `json:"solicitacaoPagador,omitempty"`
	Valor              struct {
		ModalidadeAlteracao *int32                        `json:"modalidadeAlteracao,omitempty"`
		Original            string                        `json:"original"`
		Retirada            *CobSolicitada_Valor_Retirada `json:"retirada,omitempty"`
	} `json:"valor"`
}
type CobSolicitada_Devedor struct{ union json.RawMessage }
type CobSolicitadaValorRetirada0 struct {
	Saque *struct {
		ModalidadeAgente          CobSolicitadaValorRetirada0SaqueModalidadeAgente `json:"modalidadeAgente"`
		ModalidadeAlteracao       *int32                                           `json:"modalidadeAlteracao,omitempty"`
		PrestadorDoServicoDeSaque string                                           `json:"prestadorDoServicoDeSaque"`
		Valor                     string                                           `json:"valor"`
	} `json:"saque,omitempty"`
}
type CobSolicitadaValorRetirada0SaqueModalidadeAgente string
type CobSolicitadaValorRetirada1 struct {
	Troco *struct {
		ModalidadeAgente          CobSolicitadaValorRetirada1TrocoModalidadeAgente `json:"modalidadeAgente"`
		ModalidadeAlteracao       *int32                                           `json:"modalidadeAlteracao,omitempty"`
		PrestadorDoServicoDeSaque string                                           `json:"prestadorDoServicoDeSaque"`
		Valor                     string                                           `json:"valor"`
	} `json:"troco,omitempty"`
}
type CobSolicitadaValorRetirada1TrocoModalidadeAgente string
type CobSolicitada_Valor_Retirada struct{ union json.RawMessage }
type CobStatus string
type CobVCompleta struct {
	Calendario *struct {
		Criacao                time.Time          `json:"criacao"`
		DataDeVencimento       openapi_types.Date `json:"dataDeVencimento"`
		ValidadeAposVencimento int32              `json:"validadeAposVencimento"`
	} `json:"calendario,omitempty"`
	Chave          *string               `json:"chave,omitempty"`
	Devedor        *CobVCompleta_Devedor `json:"devedor,omitempty"`
	InfoAdicionais *[]struct {
		Nome  string `json:"nome"`
		Valor string `json:"valor"`
	} `json:"infoAdicionais,omitempty"`
	Loc *struct {
		Criacao  *time.Time             `json:"criacao,omitempty"`
		Id       *PayloadLocationId     `json:"id,omitempty"`
		Location *string                `json:"location,omitempty"`
		TipoCob  CobVCompletaLocTipoCob `json:"tipoCob"`
	} `json:"loc,omitempty"`
	Pix *[]struct {
		Chave            *string                            `json:"chave,omitempty"`
		ComponentesValor *CobVCompleta_Pix_ComponentesValor `json:"componentesValor,omitempty"`
		Devolucoes       *[]Devolucao                       `json:"devolucoes,omitempty"`
		EndToEndId       EndToEndId                         `json:"endToEndId"`
		Horario          time.Time                          `json:"horario"`
		InfoPagador      *string                            `json:"infoPagador,omitempty"`
		Txid             *string                            `json:"txid,omitempty"`
		Valor            string                             `json:"valor"`
	} `json:"pix,omitempty"`
	PixCopiaECola      *string                 `json:"pixCopiaECola,omitempty"`
	Recebedor          *CobVCompleta_Recebedor `json:"recebedor,omitempty"`
	Revisao            *Revisao                `json:"revisao,omitempty"`
	SolicitacaoPagador *string                 `json:"solicitacaoPagador,omitempty"`
	Status             CobVStatus              `json:"status"`
	Txid               *TxId                   `json:"txid,omitempty"`
	Valor              *struct {
		Abatimento *struct {
			Modalidade int32  `json:"modalidade"`
			ValorPerc  string `json:"valorPerc"`
		} `json:"abatimento,omitempty"`
		Desconto *CobVCompleta_Valor_Desconto `json:"desconto,omitempty"`
		Juros    *struct {
			Modalidade int32  `json:"modalidade"`
			ValorPerc  string `json:"valorPerc"`
		} `json:"juros,omitempty"`
		Multa *struct {
			Modalidade int32  `json:"modalidade"`
			ValorPerc  string `json:"valorPerc"`
		} `json:"multa,omitempty"`
		Original string `json:"original"`
	} `json:"valor,omitempty"`
}
type CobVCompleta_Devedor struct {
	Cep        *string `json:"cep,omitempty"`
	Cidade     *string `json:"cidade,omitempty"`
	Email      *string `json:"email,omitempty"`
	Logradouro *string `json:"logradouro,omitempty"`
	Uf         *string `json:"uf,omitempty"`
	union      json.RawMessage
}
type CobVCompletaLocTipoCob string
type CobVCompleta_Pix_ComponentesValor struct{ union json.RawMessage }
type CobVCompletaRecebedor1 struct {
	Cnpj         string  `json:"cnpj"`
	Nome         string  `json:"nome"`
	NomeFantasia *string `json:"nomeFantasia,omitempty"`
}
type CobVCompleta_Recebedor struct {
	Cep        string `json:"cep"`
	Cidade     string `json:"cidade"`
	Logradouro string `json:"logradouro"`
	Uf         string `json:"uf"`
	union      json.RawMessage
}
type CobVCompletaValorDesconto0 struct {
	DescontoDataFixa *[]struct {
		Data      openapi_types.Date `json:"data"`
		ValorPerc string             `json:"valorPerc"`
	} `json:"descontoDataFixa,omitempty"`
}
type CobVCompletaValorDesconto1 struct {
	ValorPerc string `json:"valorPerc"`
}
type CobVCompleta_Valor_Desconto struct {
	Modalidade int32 `json:"modalidade"`
	union      json.RawMessage
}
type CobVGerada struct {
	Calendario struct {
		Criacao                time.Time          `json:"criacao"`
		DataDeVencimento       openapi_types.Date `json:"dataDeVencimento"`
		ValidadeAposVencimento int32              `json:"validadeAposVencimento"`
	} `json:"calendario"`
	Chave          string             `json:"chave"`
	Devedor        CobVGerada_Devedor `json:"devedor"`
	InfoAdicionais *[]struct {
		Nome  string `json:"nome"`
		Valor string `json:"valor"`
	} `json:"infoAdicionais,omitempty"`
	Loc *struct {
		Criacao  *time.Time           `json:"criacao,omitempty"`
		Id       *PayloadLocationId   `json:"id,omitempty"`
		Location *string              `json:"location,omitempty"`
		TipoCob  CobVGeradaLocTipoCob `json:"tipoCob"`
	} `json:"loc,omitempty"`
	PixCopiaECola      *string              `json:"pixCopiaECola,omitempty"`
	Recebedor          CobVGerada_Recebedor `json:"recebedor"`
	Revisao            *Revisao             `json:"revisao,omitempty"`
	SolicitacaoPagador *string              `json:"solicitacaoPagador,omitempty"`
	Status             CobVStatus           `json:"status"`
	Txid               TxId                 `json:"txid"`
	Valor              struct {
		Abatimento *struct {
			Modalidade int32  `json:"modalidade"`
			ValorPerc  string `json:"valorPerc"`
		} `json:"abatimento,omitempty"`
		Desconto *CobVGerada_Valor_Desconto `json:"desconto,omitempty"`
		Juros    *struct {
			Modalidade int32  `json:"modalidade"`
			ValorPerc  string `json:"valorPerc"`
		} `json:"juros,omitempty"`
		Multa *struct {
			Modalidade int32  `json:"modalidade"`
			ValorPerc  string `json:"valorPerc"`
		} `json:"multa,omitempty"`
		Original string `json:"original"`
	} `json:"valor"`
}
type CobVGerada_Devedor struct {
	Cep        *string `json:"cep,omitempty"`
	Cidade     *string `json:"cidade,omitempty"`
	Email      *string `json:"email,omitempty"`
	Logradouro *string `json:"logradouro,omitempty"`
	Uf         *string `json:"uf,omitempty"`
	union      json.RawMessage
}
type CobVGeradaLocTipoCob string
type CobVGeradaRecebedor1 struct {
	Cnpj         string  `json:"cnpj"`
	Nome         string  `json:"nome"`
	NomeFantasia *string `json:"nomeFantasia,omitempty"`
}
type CobVGerada_Recebedor struct {
	Cep        string `json:"cep"`
	Cidade     string `json:"cidade"`
	Logradouro string `json:"logradouro"`
	Uf         string `json:"uf"`
	union      json.RawMessage
}
type CobVGeradaValorDesconto0 struct {
	DescontoDataFixa *[]struct {
		Data      openapi_types.Date `json:"data"`
		ValorPerc string             `json:"valorPerc"`
	} `json:"descontoDataFixa,omitempty"`
}
type CobVGeradaValorDesconto1 struct {
	ValorPerc string `json:"valorPerc"`
}
type CobVGerada_Valor_Desconto struct {
	Modalidade int32 `json:"modalidade"`
	union      json.RawMessage
}
type CobVPayload struct {
	Calendario struct {
		Apresentacao           time.Time          `json:"apresentacao"`
		Criacao                time.Time          `json:"criacao"`
		DataDeVencimento       openapi_types.Date `json:"dataDeVencimento"`
		ValidadeAposVencimento int32              `json:"validadeAposVencimento"`
	} `json:"calendario"`
	Chave          string              `json:"chave"`
	Devedor        CobVPayload_Devedor `json:"devedor"`
	InfoAdicionais *[]struct {
		Nome  string `json:"nome"`
		Valor string `json:"valor"`
	} `json:"infoAdicionais,omitempty"`
	Recebedor          CobVPayload_Recebedor `json:"recebedor"`
	Revisao            *Revisao              `json:"revisao,omitempty"`
	SolicitacaoPagador *string               `json:"solicitacaoPagador,omitempty"`
	Status             CobVStatus            `json:"status"`
	Txid               TxId                  `json:"txid"`
	Valor              CobVPayloadValor      `json:"valor"`
}
type CobVPayload_Devedor struct{ union json.RawMessage }
type CobVPayloadRecebedor1 struct {
	Cnpj         string  `json:"cnpj"`
	Nome         string  `json:"nome"`
	NomeFantasia *string `json:"nomeFantasia,omitempty"`
}
type CobVPayload_Recebedor struct {
	Cep        string `json:"cep"`
	Cidade     string `json:"cidade"`
	Logradouro string `json:"logradouro"`
	Uf         string `json:"uf"`
	union      json.RawMessage
}
type CobVPayloadValor struct {
	Abatimento *string `json:"abatimento,omitempty"`
	Desconto   *string `json:"desconto,omitempty"`
	Final      string  `json:"final"`
	Juros      *string `json:"juros,omitempty"`
	Multa      *string `json:"multa,omitempty"`
	Original   *string `json:"original,omitempty"`
}
type CobVRevisada struct {
	Calendario     *CobDataDeVencimento  `json:"calendario,omitempty"`
	Chave          *string               `json:"chave,omitempty"`
	Devedor        *CobVRevisada_Devedor `json:"devedor,omitempty"`
	InfoAdicionais *[]struct {
		Nome  string `json:"nome"`
		Valor string `json:"valor"`
	} `json:"infoAdicionais,omitempty"`
	Loc                *PayloadLocationCob `json:"loc,omitempty"`
	SolicitacaoPagador *string             `json:"solicitacaoPagador,omitempty"`
	Status             *CobVRevisadaStatus `json:"status,omitempty"`
	Valor              *CobVValor          `json:"valor,omitempty"`
}
type CobVRevisada_Devedor struct {
	Cep        *string `json:"cep,omitempty"`
	Cidade     *string `json:"cidade,omitempty"`
	Email      *string `json:"email,omitempty"`
	Logradouro *string `json:"logradouro,omitempty"`
	Uf         *string `json:"uf,omitempty"`
	union      json.RawMessage
}
type CobVRevisadaStatus string
type CobVSolicitada struct {
	Calendario     CobDataDeVencimento    `json:"calendario"`
	Chave          string                 `json:"chave"`
	Devedor        CobVSolicitada_Devedor `json:"devedor"`
	InfoAdicionais *[]struct {
		Nome  string `json:"nome"`
		Valor string `json:"valor"`
	} `json:"infoAdicionais,omitempty"`
	Loc                *PayloadLocationCob `json:"loc,omitempty"`
	SolicitacaoPagador *string             `json:"solicitacaoPagador,omitempty"`
	Valor              struct {
		Abatimento *struct {
			Modalidade int32  `json:"modalidade"`
			ValorPerc  string `json:"valorPerc"`
		} `json:"abatimento,omitempty"`
		Desconto *CobVSolicitada_Valor_Desconto `json:"desconto,omitempty"`
		Juros    *struct {
			Modalidade int32  `json:"modalidade"`
			ValorPerc  string `json:"valorPerc"`
		} `json:"juros,omitempty"`
		Multa *struct {
			Modalidade int32  `json:"modalidade"`
			ValorPerc  string `json:"valorPerc"`
		} `json:"multa,omitempty"`
		Original string `json:"original"`
	} `json:"valor"`
}
type CobVSolicitada_Devedor struct {
	Cep        *string `json:"cep,omitempty"`
	Cidade     *string `json:"cidade,omitempty"`
	Email      *string `json:"email,omitempty"`
	Logradouro *string `json:"logradouro,omitempty"`
	Uf         *string `json:"uf,omitempty"`
	union      json.RawMessage
}
type CobVSolicitadaValorDesconto0 struct {
	DescontoDataFixa *[]struct {
		Data      openapi_types.Date `json:"data"`
		ValorPerc string             `json:"valorPerc"`
	} `json:"descontoDataFixa,omitempty"`
}
type CobVSolicitadaValorDesconto1 struct {
	ValorPerc string `json:"valorPerc"`
}
type CobVSolicitada_Valor_Desconto struct {
	Modalidade int32 `json:"modalidade"`
	union      json.RawMessage
}
type CobVStatus string
type CobVValor struct {
	Abatimento *struct {
		Modalidade int32  `json:"modalidade"`
		ValorPerc  string `json:"valorPerc"`
	} `json:"abatimento,omitempty"`
	Desconto *CobVValor_Desconto `json:"desconto,omitempty"`
	Juros    *struct {
		Modalidade int32  `json:"modalidade"`
		ValorPerc  string `json:"valorPerc"`
	} `json:"juros,omitempty"`
	Multa *struct {
		Modalidade int32  `json:"modalidade"`
		ValorPerc  string `json:"valorPerc"`
	} `json:"multa,omitempty"`
	Original *string `json:"original,omitempty"`
}
type CobVValorDesconto0 struct {
	DescontoDataFixa *[]struct {
		Data      openapi_types.Date `json:"data"`
		ValorPerc string             `json:"valorPerc"`
	} `json:"descontoDataFixa,omitempty"`
}
type CobVValorDesconto1 struct {
	ValorPerc string `json:"valorPerc"`
}
type CobVValor_Desconto struct {
	Modalidade int32 `json:"modalidade"`
	union      json.RawMessage
}
type CobValor struct {
	ModalidadeAlteracao *int32             `json:"modalidadeAlteracao,omitempty"`
	Original            *string            `json:"original,omitempty"`
	Retirada            *CobValor_Retirada `json:"retirada,omitempty"`
}
type CobValorRetirada0 struct {
	Saque *struct {
		ModalidadeAgente          CobValorRetirada0SaqueModalidadeAgente `json:"modalidadeAgente"`
		ModalidadeAlteracao       *int32                                 `json:"modalidadeAlteracao,omitempty"`
		PrestadorDoServicoDeSaque string                                 `json:"prestadorDoServicoDeSaque"`
		Valor                     string                                 `json:"valor"`
	} `json:"saque,omitempty"`
}
type CobValorRetirada0SaqueModalidadeAgente string
type CobValorRetirada1 struct {
	Troco *struct {
		ModalidadeAgente          CobValorRetirada1TrocoModalidadeAgente `json:"modalidadeAgente"`
		ModalidadeAlteracao       *int32                                 `json:"modalidadeAlteracao,omitempty"`
		PrestadorDoServicoDeSaque string                                 `json:"prestadorDoServicoDeSaque"`
		Valor                     string                                 `json:"valor"`
	} `json:"troco,omitempty"`
}
type CobValorRetirada1TrocoModalidadeAgente string
type CobValor_Retirada struct{ union json.RawMessage }
type CobsConsultadas struct {
	Cobs []struct {
		Calendario *struct {
			Criacao   time.Time `json:"criacao"`
			Expiracao int32     `json:"expiracao"`
		} `json:"calendario,omitempty"`
		Chave          *string                       `json:"chave,omitempty"`
		Devedor        *CobsConsultadas_Cobs_Devedor `json:"devedor,omitempty"`
		InfoAdicionais *[]struct {
			Nome  string `json:"nome"`
			Valor string `json:"valor"`
		} `json:"infoAdicionais,omitempty"`
		Loc *struct {
			Criacao  *time.Time                    `json:"criacao,omitempty"`
			Id       *PayloadLocationId            `json:"id,omitempty"`
			Location *string                       `json:"location,omitempty"`
			TipoCob  CobsConsultadasCobsLocTipoCob `json:"tipoCob"`
		} `json:"loc,omitempty"`
		Location *string `json:"location,omitempty"`
		Pix      *[]struct {
			Chave            *string                                    `json:"chave,omitempty"`
			ComponentesValor *CobsConsultadas_Cobs_Pix_ComponentesValor `json:"componentesValor,omitempty"`
			Devolucoes       *[]Devolucao                               `json:"devolucoes,omitempty"`
			EndToEndId       EndToEndId                                 `json:"endToEndId"`
			Horario          time.Time                                  `json:"horario"`
			InfoPagador      *string                                    `json:"infoPagador,omitempty"`
			Txid             *string                                    `json:"txid,omitempty"`
			Valor            string                                     `json:"valor"`
		} `json:"pix,omitempty"`
		PixCopiaECola      *string   `json:"pixCopiaECola,omitempty"`
		Revisao            *Revisao  `json:"revisao,omitempty"`
		SolicitacaoPagador *string   `json:"solicitacaoPagador,omitempty"`
		Status             CobStatus `json:"status"`
		Txid               TxId      `json:"txid"`
		Valor              *struct {
			ModalidadeAlteracao *int32                               `json:"modalidadeAlteracao,omitempty"`
			Original            string                               `json:"original"`
			Retirada            *CobsConsultadas_Cobs_Valor_Retirada `json:"retirada,omitempty"`
		} `json:"valor,omitempty"`
	} `json:"cobs"`
	Parametros ParametrosConsultaCob `json:"parametros"`
}
type CobsConsultadas_Cobs_Devedor struct{ union json.RawMessage }
type CobsConsultadasCobsLocTipoCob string
type CobsConsultadas_Cobs_Pix_ComponentesValor struct{ union json.RawMessage }
type CobsConsultadasCobsValorRetirada0 struct {
	Saque *struct {
		ModalidadeAgente          CobsConsultadasCobsValorRetirada0SaqueModalidadeAgente `json:"modalidadeAgente"`
		ModalidadeAlteracao       *int32                                                 `json:"modalidadeAlteracao,omitempty"`
		PrestadorDoServicoDeSaque string                                                 `json:"prestadorDoServicoDeSaque"`
		Valor                     string                                                 `json:"valor"`
	} `json:"saque,omitempty"`
}
type CobsConsultadasCobsValorRetirada0SaqueModalidadeAgente string
type CobsConsultadasCobsValorRetirada1 struct {
	Troco *struct {
		ModalidadeAgente          CobsConsultadasCobsValorRetirada1TrocoModalidadeAgente `json:"modalidadeAgente"`
		ModalidadeAlteracao       *int32                                                 `json:"modalidadeAlteracao,omitempty"`
		PrestadorDoServicoDeSaque string                                                 `json:"prestadorDoServicoDeSaque"`
		Valor                     string                                                 `json:"valor"`
	} `json:"troco,omitempty"`
}
type CobsConsultadasCobsValorRetirada1TrocoModalidadeAgente string
type CobsConsultadas_Cobs_Valor_Retirada struct{ union json.RawMessage }
type CobsRConsultadas struct {
	Cobsr      []CobRCompleta         `json:"cobsr"`
	Parametros ParametrosConsultaCobR `json:"parametros"`
}
type CobsVConsultadas struct {
	Cobs []struct {
		Calendario *struct {
			Criacao                time.Time          `json:"criacao"`
			DataDeVencimento       openapi_types.Date `json:"dataDeVencimento"`
			ValidadeAposVencimento int32              `json:"validadeAposVencimento"`
		} `json:"calendario,omitempty"`
		Chave          *string                        `json:"chave,omitempty"`
		Devedor        *CobsVConsultadas_Cobs_Devedor `json:"devedor,omitempty"`
		InfoAdicionais *[]struct {
			Nome  string `json:"nome"`
			Valor string `json:"valor"`
		} `json:"infoAdicionais,omitempty"`
		Loc *struct {
			Criacao  *time.Time                     `json:"criacao,omitempty"`
			Id       *PayloadLocationId             `json:"id,omitempty"`
			Location *string                        `json:"location,omitempty"`
			TipoCob  CobsVConsultadasCobsLocTipoCob `json:"tipoCob"`
		} `json:"loc,omitempty"`
		Pix *[]struct {
			Chave            *string                                     `json:"chave,omitempty"`
			ComponentesValor *CobsVConsultadas_Cobs_Pix_ComponentesValor `json:"componentesValor,omitempty"`
			Devolucoes       *[]Devolucao                                `json:"devolucoes,omitempty"`
			EndToEndId       EndToEndId                                  `json:"endToEndId"`
			Horario          time.Time                                   `json:"horario"`
			InfoPagador      *string                                     `json:"infoPagador,omitempty"`
			Txid             *string                                     `json:"txid,omitempty"`
			Valor            string                                      `json:"valor"`
		} `json:"pix,omitempty"`
		PixCopiaECola      *string                          `json:"pixCopiaECola,omitempty"`
		Recebedor          *CobsVConsultadas_Cobs_Recebedor `json:"recebedor,omitempty"`
		Revisao            *Revisao                         `json:"revisao,omitempty"`
		SolicitacaoPagador *string                          `json:"solicitacaoPagador,omitempty"`
		Status             CobVStatus                       `json:"status"`
		Txid               TxId                             `json:"txid"`
		Valor              *struct {
			Abatimento *struct {
				Modalidade int32  `json:"modalidade"`
				ValorPerc  string `json:"valorPerc"`
			} `json:"abatimento,omitempty"`
			Desconto *CobsVConsultadas_Cobs_Valor_Desconto `json:"desconto,omitempty"`
			Juros    *struct {
				Modalidade int32  `json:"modalidade"`
				ValorPerc  string `json:"valorPerc"`
			} `json:"juros,omitempty"`
			Multa *struct {
				Modalidade int32  `json:"modalidade"`
				ValorPerc  string `json:"valorPerc"`
			} `json:"multa,omitempty"`
			Original string `json:"original"`
		} `json:"valor,omitempty"`
	} `json:"cobs"`
	Parametros ParametrosConsultaCob `json:"parametros"`
}
type CobsVConsultadas_Cobs_Devedor struct {
	Cep        *string `json:"cep,omitempty"`
	Cidade     *string `json:"cidade,omitempty"`
	Email      *string `json:"email,omitempty"`
	Logradouro *string `json:"logradouro,omitempty"`
	Uf         *string `json:"uf,omitempty"`
	union      json.RawMessage
}
type CobsVConsultadasCobsLocTipoCob string
type CobsVConsultadas_Cobs_Pix_ComponentesValor struct{ union json.RawMessage }
type CobsVConsultadasCobsRecebedor1 struct {
	Cnpj         string  `json:"cnpj"`
	Nome         string  `json:"nome"`
	NomeFantasia *string `json:"nomeFantasia,omitempty"`
}
type CobsVConsultadas_Cobs_Recebedor struct {
	Cep        string `json:"cep"`
	Cidade     string `json:"cidade"`
	Logradouro string `json:"logradouro"`
	Uf         string `json:"uf"`
	union      json.RawMessage
}
type CobsVConsultadasCobsValorDesconto0 struct {
	DescontoDataFixa *[]struct {
		Data      openapi_types.Date `json:"data"`
		ValorPerc string             `json:"valorPerc"`
	} `json:"descontoDataFixa,omitempty"`
}
type CobsVConsultadasCobsValorDesconto1 struct {
	ValorPerc string `json:"valorPerc"`
}
type CobsVConsultadas_Cobs_Valor_Desconto struct {
	Modalidade int32 `json:"modalidade"`
	union      json.RawMessage
}
type DadosBancarios struct {
	Agencia          *string `json:"agencia,omitempty"`
	Conta            string  `json:"conta"`
	IspbParticipante string  `json:"ispbParticipante"`
}
type DadosBancariosRecebedor struct {
	Agencia   *string                          `json:"agencia,omitempty"`
	Conta     string                           `json:"conta"`
	TipoConta DadosBancariosRecebedorTipoConta `json:"tipoConta"`
}
type DadosBancariosRecebedorTipoConta string
type DadosComplementaresPessoa struct {
	Cep        *string `json:"cep,omitempty"`
	Cidade     *string `json:"cidade,omitempty"`
	Logradouro *string `json:"logradouro,omitempty"`
	Uf         *string `json:"uf,omitempty"`
}
type DadosDevedor struct {
	Devedor *DadosDevedor_Devedor `json:"devedor,omitempty"`
}
type DadosDevedor_Devedor struct {
	Cep        *string `json:"cep,omitempty"`
	Cidade     *string `json:"cidade,omitempty"`
	Email      *string `json:"email,omitempty"`
	Logradouro *string `json:"logradouro,omitempty"`
	Uf         *string `json:"uf,omitempty"`
	union      json.RawMessage
}
type DadosDevedorRecorrencia struct {
	Devedor *struct {
		Cep        *string `json:"cep,omitempty"`
		Cidade     *string `json:"cidade,omitempty"`
		Email      *string `json:"email,omitempty"`
		Logradouro *string `json:"logradouro,omitempty"`
		Uf         *string `json:"uf,omitempty"`
	} `json:"devedor,omitempty"`
}
type DadosPagadorRec struct {
	Pagador *DadosPagadorRec_Pagador `json:"pagador,omitempty"`
}
type DadosPagadorRec_Pagador struct {
	CodMun           *string `json:"codMun,omitempty"`
	IspbParticipante *string `json:"ispbParticipante,omitempty"`
	union            json.RawMessage
}
type DadosRecebedor struct {
	Recebedor *DadosRecebedor_Recebedor `json:"recebedor,omitempty"`
}
type DadosRecebedorRecebedor1 struct {
	Cnpj         string  `json:"cnpj"`
	Nome         string  `json:"nome"`
	NomeFantasia *string `json:"nomeFantasia,omitempty"`
}
type DadosRecebedor_Recebedor struct {
	Cep        string `json:"cep"`
	Cidade     string `json:"cidade"`
	Logradouro string `json:"logradouro"`
	Uf         string `json:"uf"`
	union      json.RawMessage
}
type Devolucao struct {
	Descricao *string `json:"descricao,omitempty"`
	Horario   struct {
		Liquidacao  *time.Time `json:"liquidacao,omitempty"`
		Solicitacao *time.Time `json:"solicitacao,omitempty"`
	} `json:"horario"`
	Id       DevolucaoId        `json:"id"`
	Motivo   *string            `json:"motivo,omitempty"`
	Natureza *DevolucaoNatureza `json:"natureza,omitempty"`
	RtrId    string             `json:"rtrId"`
	Status   DevolucaoStatus    `json:"status"`
	Valor    string             `json:"valor"`
}
type DevolucaoStatus string
type DevolucaoId = string
type DevolucaoNatureza string
type DevolucaoNaturezaPixAutomatico string
type DevolucaoPixAutomatico struct {
	Descricao *string `json:"descricao,omitempty"`
	Horario   struct {
		Liquidacao  *time.Time `json:"liquidacao,omitempty"`
		Solicitacao *time.Time `json:"solicitacao,omitempty"`
	} `json:"horario"`
	Id       DevolucaoId                     `json:"id"`
	Motivo   *string                         `json:"motivo,omitempty"`
	Natureza *DevolucaoNaturezaPixAutomatico `json:"natureza,omitempty"`
	RtrId    string                          `json:"rtrId"`
	Status   DevolucaoPixAutomaticoStatus    `json:"status"`
	Valor    string                          `json:"valor"`
}
type DevolucaoPixAutomaticoStatus string
type DevolucaoSolicitada struct {
	Descricao *string                      `json:"descricao,omitempty"`
	Natureza  *DevolucaoSolicitadaNatureza `json:"natureza,omitempty"`
	Valor     string                       `json:"valor"`
}
type DevolucaoSolicitadaNatureza string
type EndToEndId = string
type Fim = time.Time
type InfoBaseAgenciaConta struct {
	Agencia string `json:"agencia"`
	Conta   string `json:"conta"`
}
type InfoBaseChave struct {
	Chave string            `json:"chave"`
	Tipo  InfoBaseChaveTipo `json:"tipo"`
}
type InfoBaseChaveTipo string
type Inicio = time.Time
type LoteCobVConsultado struct {
	Cobsv []struct {
		Criacao  *time.Time                    `json:"criacao,omitempty"`
		Problema *Problema                     `json:"problema,omitempty"`
		Status   LoteCobVConsultadoCobsvStatus `json:"status"`
		Txid     TxId                          `json:"txid"`
	} `json:"cobsv"`
	Criacao   time.Time `json:"criacao"`
	Descricao string    `json:"descricao"`
	Id        int64     `json:"id"`
}
type LoteCobVConsultadoCobsvStatus string
type LoteCobVGerado struct {
	Cobsv     []CobVGerada `json:"cobsv"`
	Criacao   time.Time    `json:"criacao"`
	Descricao string       `json:"descricao"`
	Id        int64        `json:"id"`
}
type LotesCobVConsultados struct {
	Lotes      []LoteCobVConsultado   `json:"lotes"`
	Parametros ParametrosConsultaLote `json:"parametros"`
}
type Paginacao struct {
	ItensPorPagina         int `json:"itensPorPagina"`
	PaginaAtual            int `json:"paginaAtual"`
	QuantidadeDePaginas    int `json:"quantidadeDePaginas"`
	QuantidadeTotalDeItens int `json:"quantidadeTotalDeItens"`
}
type ParametrosConsultaCob struct {
	Cnpj             *string   `json:"cnpj,omitempty"`
	Cpf              *string   `json:"cpf,omitempty"`
	Fim              time.Time `json:"fim"`
	Inicio           time.Time `json:"inicio"`
	LocationPresente *bool     `json:"locationPresente,omitempty"`
	Paginacao        Paginacao `json:"paginacao"`
	Status           *string   `json:"status,omitempty"`
}
type ParametrosConsultaCobR struct {
	Cnpj      *string   `json:"cnpj,omitempty"`
	Cpf       *string   `json:"cpf,omitempty"`
	Fim       time.Time `json:"fim"`
	IdRec     *RecId    `json:"idRec,omitempty"`
	Inicio    time.Time `json:"inicio"`
	Paginacao Paginacao `json:"paginacao"`
	Recebedor *struct {
		Convenio *string `json:"convenio,omitempty"`
	} `json:"recebedor,omitempty"`
	Status *string `json:"status,omitempty"`
}
type ParametrosConsultaLote struct {
	Fim       time.Time `json:"fim"`
	Inicio    time.Time `json:"inicio"`
	Paginacao Paginacao `json:"paginacao"`
}
type ParametrosConsultaPayloadLocation struct {
	Fim          time.Time                                 `json:"fim"`
	Inicio       time.Time                                 `json:"inicio"`
	Paginacao    Paginacao                                 `json:"paginacao"`
	TipoCob      *ParametrosConsultaPayloadLocationTipoCob `json:"tipoCob,omitempty"`
	TxIdPresente *bool                                     `json:"txIdPresente,omitempty"`
}
type ParametrosConsultaPayloadLocationTipoCob string
type ParametrosConsultaPayloadLocationRec struct {
	Fim           time.Time `json:"fim"`
	IdRecPresente *bool     `json:"idRecPresente,omitempty"`
	Inicio        time.Time `json:"inicio"`
	Paginacao     Paginacao `json:"paginacao"`
	Recebedor     *struct {
		Convenio *string `json:"convenio,omitempty"`
	} `json:"recebedor,omitempty"`
}
type ParametrosConsultaPix struct {
	Cnpj              *string   `json:"cnpj,omitempty"`
	Cpf               *string   `json:"cpf,omitempty"`
	DevolucaoPresente *bool     `json:"devolucaoPresente,omitempty"`
	Fim               time.Time `json:"fim"`
	FinalidadeMED     *bool     `json:"finalidadeMED,omitempty"`
	Inicio            time.Time `json:"inicio"`
	Paginacao         Paginacao `json:"paginacao"`
	TxIdPresente      *bool     `json:"txIdPresente,omitempty"`
	Txid              *string   `json:"txid,omitempty"`
}
type ParametrosConsultaRec struct {
	Cnpj             *string   `json:"cnpj,omitempty"`
	Cpf              *string   `json:"cpf,omitempty"`
	Fim              time.Time `json:"fim"`
	Inicio           time.Time `json:"inicio"`
	LocationPresente *bool     `json:"locationPresente,omitempty"`
	Paginacao        Paginacao `json:"paginacao"`
	Recebedor        *struct {
		Convenio *string `json:"convenio,omitempty"`
	} `json:"recebedor,omitempty"`
	Status *string `json:"status,omitempty"`
}
type ParametrosConsultaWebhooks struct {
	Fim       *time.Time `json:"fim,omitempty"`
	Inicio    *time.Time `json:"inicio,omitempty"`
	Paginacao *Paginacao `json:"paginacao,omitempty"`
}
type PayloadLocation struct {
	Criacao  *time.Time             `json:"criacao,omitempty"`
	Id       *PayloadLocationId     `json:"id,omitempty"`
	Location *string                `json:"location,omitempty"`
	TipoCob  PayloadLocationTipoCob `json:"tipoCob"`
}
type PayloadLocationTipoCob string
type PayloadLocationCob struct {
	Id *PayloadLocationId `json:"id,omitempty"`
}
type PayloadLocationCompleta struct {
	Criacao  *time.Time                     `json:"criacao,omitempty"`
	Id       *PayloadLocationId             `json:"id,omitempty"`
	Location *string                        `json:"location,omitempty"`
	TipoCob  PayloadLocationCompletaTipoCob `json:"tipoCob"`
	Txid     *TxId                          `json:"txid,omitempty"`
}
type PayloadLocationCompletaTipoCob string
type PayloadLocationConsultadas struct {
	Loc        []PayloadLocationCompleta         `json:"loc"`
	Parametros ParametrosConsultaPayloadLocation `json:"parametros"`
}
type PayloadLocationId = int64
type PayloadLocationRecCompleta struct {
	Criacao  *time.Time           `json:"criacao,omitempty"`
	Id       PayloadLocationRecId `json:"id"`
	IdRec    *RecId               `json:"idRec,omitempty"`
	Location *string              `json:"location,omitempty"`
}
type PayloadLocationRecConsultadas struct {
	Loc        []PayloadLocationRecCompleta         `json:"loc"`
	Parametros ParametrosConsultaPayloadLocationRec `json:"parametros"`
}
type PayloadLocationRecGerada struct {
	Criacao  *time.Time           `json:"criacao,omitempty"`
	Id       PayloadLocationRecId `json:"id"`
	Location *string              `json:"location,omitempty"`
}
type PayloadLocationRecId = int64
type PayloadLocationRecSolicitada struct {
	Tipo PayloadLocationRecSolicitadaTipo `json:"tipo"`
}
type PayloadLocationRecSolicitadaTipo string
type PayloadLocationSolicitada struct {
	TipoCob PayloadLocationSolicitadaTipoCob `json:"tipoCob"`
}
type PayloadLocationSolicitadaTipoCob string
type PessoaFisica struct {
	Cpf  string `json:"cpf"`
	Nome string `json:"nome"`
}
type PessoaFisicaRecorrencia struct {
	Cpf  string `json:"cpf"`
	Nome string `json:"nome"`
}
type PessoaJuridica struct {
	Cnpj string `json:"cnpj"`
	Nome string `json:"nome"`
}
type PessoaJuridicaRecorrencia struct {
	Cnpj string `json:"cnpj"`
	Nome string `json:"nome"`
}
type Pix struct {
	Chave            *string               `json:"chave,omitempty"`
	ComponentesValor *Pix_ComponentesValor `json:"componentesValor,omitempty"`
	Devolucoes       *[]Devolucao          `json:"devolucoes,omitempty"`
	EndToEndId       EndToEndId            `json:"endToEndId"`
	Horario          time.Time             `json:"horario"`
	InfoPagador      *string               `json:"infoPagador,omitempty"`
	Txid             *string               `json:"txid,omitempty"`
	Valor            string                `json:"valor"`
}
type Pix_ComponentesValor struct{ union json.RawMessage }
type PixAutomatico struct {
	ComponentesValor *PixAutomatico_ComponentesValor `json:"componentesValor,omitempty"`
	Devolucoes       *[]DevolucaoPixAutomatico       `json:"devolucoes,omitempty"`
	EndToEndId       EndToEndId                      `json:"endToEndId"`
	Horario          time.Time                       `json:"horario"`
	InfoPagador      *string                         `json:"infoPagador,omitempty"`
	Txid             string                          `json:"txid"`
	Valor            string                          `json:"valor"`
}
type PixAutomatico_ComponentesValor struct{ union json.RawMessage }
type PixConsultados struct {
	Parametros ParametrosConsultaPix `json:"parametros"`
	Pix        *[]Pix                `json:"pix,omitempty"`
}
type PixValorAbatimento struct {
	Abatimento *struct {
		Valor string `json:"valor"`
	} `json:"abatimento,omitempty"`
}
type PixValorDesconto struct {
	Desconto *struct {
		Valor string `json:"valor"`
	} `json:"desconto,omitempty"`
}
type PixValorJuros struct {
	Juros *struct {
		Valor string `json:"valor"`
	} `json:"juros,omitempty"`
}
type PixValorMulta struct {
	Multa *struct {
		Valor string `json:"valor"`
	} `json:"multa,omitempty"`
}
type PixValorOriginal struct {
	Original *struct {
		Valor string `json:"valor"`
	} `json:"original,omitempty"`
}
type PixValorSaque struct {
	Saque *struct {
		ModalidadeAgente          PixValorSaqueSaqueModalidadeAgente `json:"modalidadeAgente"`
		PrestadorDoServicoDeSaque string                             `json:"prestadorDoServicoDeSaque"`
		Valor                     string                             `json:"valor"`
	} `json:"saque,omitempty"`
}
type PixValorSaqueSaqueModalidadeAgente string
type PixValorTroco struct {
	Troco *struct {
		ModalidadeAgente          PixValorTrocoTrocoModalidadeAgente `json:"modalidadeAgente"`
		PrestadorDoServicoDeSaque string                             `json:"prestadorDoServicoDeSaque"`
		Valor                     string                             `json:"valor"`
	} `json:"troco,omitempty"`
}
type PixValorTrocoTrocoModalidadeAgente string
type Problema struct {
	CorrelationId *string     `json:"correlationId,omitempty"`
	Detail        *string     `json:"detail,omitempty"`
	Status        int         `json:"status"`
	Title         string      `json:"title"`
	Type          string      `json:"type"`
	Violacoes     *[]Violacao `json:"violacoes,omitempty"`
}
type RecAtivacao struct {
	Ativacao *struct {
		DadosJornada *RecAtivacao_Ativacao_DadosJornada `json:"dadosJornada,omitempty"`
		TipoJornada  RecAtivacaoAtivacaoTipoJornada     `json:"tipoJornada"`
	} `json:"ativacao,omitempty"`
}
type RecAtivacaoAtivacaoDadosJornada0 struct {
	Txid TxId `json:"txid"`
}
type RecAtivacao_Ativacao_DadosJornada struct{ union json.RawMessage }
type RecAtivacaoAtivacaoTipoJornada string
type RecAtivacaoSolicitada struct {
	Ativacao *struct {
		DadosJornada *RecAtivacaoSolicitada_Ativacao_DadosJornada `json:"dadosJornada,omitempty"`
	} `json:"ativacao,omitempty"`
}
type RecAtivacaoSolicitadaAtivacaoDadosJornada0 struct {
	Txid TxId `json:"txid"`
}
type RecAtivacaoSolicitada_Ativacao_DadosJornada struct{ union json.RawMessage }
type RecAtualizacao struct {
	Atualizacao []struct {
		Data   time.Time                       `json:"data"`
		Status RecAtualizacaoAtualizacaoStatus `json:"status"`
	} `json:"atualizacao"`
}
type RecAtualizacaoAtualizacaoStatus string
type RecBase struct {
	Calendario struct {
		DataFinal     *openapi_types.Date            `json:"dataFinal,omitempty"`
		DataInicial   openapi_types.Date             `json:"dataInicial"`
		Periodicidade RecBaseCalendarioPeriodicidade `json:"periodicidade"`
	} `json:"calendario"`
	Valor *struct {
		ValorMinimoRecebedor *string `json:"valorMinimoRecebedor,omitempty"`
		ValorRec             *string `json:"valorRec,omitempty"`
	} `json:"valor,omitempty"`
	Vinculo struct {
		Contrato string                  `json:"contrato"`
		Devedor  RecBase_Vinculo_Devedor `json:"devedor"`
		Objeto   *string                 `json:"objeto,omitempty"`
	} `json:"vinculo"`
}
type RecBaseCalendarioPeriodicidade string
type RecBase_Vinculo_Devedor struct{ union json.RawMessage }
type RecCompleta struct {
	Ativacao *struct {
		DadosJornada *RecCompleta_Ativacao_DadosJornada `json:"dadosJornada,omitempty"`
		TipoJornada  RecCompletaAtivacaoTipoJornada     `json:"tipoJornada"`
	} `json:"ativacao,omitempty"`
	Atualizacao []struct {
		Data   time.Time                    `json:"data"`
		Status RecCompletaAtualizacaoStatus `json:"status"`
	} `json:"atualizacao"`
	Calendario struct {
		DataFinal     *openapi_types.Date                `json:"dataFinal,omitempty"`
		DataInicial   openapi_types.Date                 `json:"dataInicial"`
		Periodicidade RecCompletaCalendarioPeriodicidade `json:"periodicidade"`
	} `json:"calendario"`
	DadosQR *struct {
		Jornada       *RecCompletaDadosQRJornada `json:"jornada,omitempty"`
		PixCopiaECola *string                    `json:"pixCopiaECola,omitempty"`
	} `json:"dadosQR,omitempty"`
	Encerramento        *RecCompleta_Encerramento      `json:"encerramento,omitempty"`
	IdRec               RecId                          `json:"idRec"`
	Loc                 *PayloadLocationRecCompleta    `json:"loc,omitempty"`
	Pagador             *RecCompleta_Pagador           `json:"pagador,omitempty"`
	PoliticaRetentativa RecCompletaPoliticaRetentativa `json:"politicaRetentativa"`
	Recebedor           RecCompleta_Recebedor          `json:"recebedor"`
	Solicitacao         *[]SolicRecCompleta            `json:"solicitacao,omitempty"`
	Status              RecCompletaStatus              `json:"status"`
	Valor               *struct {
		ValorMinimoRecebedor *string `json:"valorMinimoRecebedor,omitempty"`
		ValorRec             *string `json:"valorRec,omitempty"`
	} `json:"valor,omitempty"`
	Vinculo struct {
		Contrato string                      `json:"contrato"`
		Devedor  RecCompleta_Vinculo_Devedor `json:"devedor"`
		Objeto   *string                     `json:"objeto,omitempty"`
	} `json:"vinculo"`
}
type RecCompletaAtivacaoDadosJornada0 struct {
	Txid TxId `json:"txid"`
}
type RecCompleta_Ativacao_DadosJornada struct{ union json.RawMessage }
type RecCompletaAtivacaoTipoJornada string
type RecCompletaAtualizacaoStatus string
type RecCompletaCalendarioPeriodicidade string
type RecCompletaDadosQRJornada string
type RecCompletaEncerramento0 struct {
	Rejeicao *struct {
		Codigo    RecCompletaEncerramento0RejeicaoCodigo `json:"codigo"`
		Descricao string                                 `json:"descricao"`
	} `json:"rejeicao,omitempty"`
}
type RecCompletaEncerramento0RejeicaoCodigo string
type RecCompletaEncerramento1 struct {
	Cancelamento *struct {
		Codigo      RecCompletaEncerramento1CancelamentoCodigo      `json:"codigo"`
		Descricao   string                                          `json:"descricao"`
		Solicitante RecCompletaEncerramento1CancelamentoSolicitante `json:"solicitante"`
	} `json:"cancelamento,omitempty"`
}
type RecCompletaEncerramento1CancelamentoCodigo string
type RecCompletaEncerramento1CancelamentoSolicitante string
type RecCompleta_Encerramento struct{ union json.RawMessage }
type RecCompleta_Pagador struct {
	CodMun           *string `json:"codMun,omitempty"`
	IspbParticipante *string `json:"ispbParticipante,omitempty"`
	union            json.RawMessage
}
type RecCompletaPoliticaRetentativa string
type RecCompleta_Recebedor struct {
	Convenio *string `json:"convenio,omitempty"`
	union    json.RawMessage
}
type RecCompletaStatus string
type RecCompleta_Vinculo_Devedor struct{ union json.RawMessage }
type RecCompletaPesquisada struct {
	Ativacao *struct {
		DadosJornada *RecCompletaPesquisada_Ativacao_DadosJornada `json:"dadosJornada,omitempty"`
		TipoJornada  RecCompletaPesquisadaAtivacaoTipoJornada     `json:"tipoJornada"`
	} `json:"ativacao,omitempty"`
	Atualizacao []struct {
		Data   time.Time                              `json:"data"`
		Status RecCompletaPesquisadaAtualizacaoStatus `json:"status"`
	} `json:"atualizacao"`
	Calendario struct {
		DataFinal     *openapi_types.Date                          `json:"dataFinal,omitempty"`
		DataInicial   openapi_types.Date                           `json:"dataInicial"`
		Periodicidade RecCompletaPesquisadaCalendarioPeriodicidade `json:"periodicidade"`
	} `json:"calendario"`
	Encerramento        *RecCompletaPesquisada_Encerramento      `json:"encerramento,omitempty"`
	IdRec               RecId                                    `json:"idRec"`
	Loc                 *PayloadLocationRecCompleta              `json:"loc,omitempty"`
	Pagador             *RecCompletaPesquisada_Pagador           `json:"pagador,omitempty"`
	PoliticaRetentativa RecCompletaPesquisadaPoliticaRetentativa `json:"politicaRetentativa"`
	Recebedor           RecCompletaPesquisada_Recebedor          `json:"recebedor"`
	Solicitacao         *[]SolicRecCompleta                      `json:"solicitacao,omitempty"`
	Status              RecCompletaPesquisadaStatus              `json:"status"`
	Valor               *struct {
		ValorMinimoRecebedor *string `json:"valorMinimoRecebedor,omitempty"`
		ValorRec             *string `json:"valorRec,omitempty"`
	} `json:"valor,omitempty"`
	Vinculo struct {
		Contrato string                                `json:"contrato"`
		Devedor  RecCompletaPesquisada_Vinculo_Devedor `json:"devedor"`
		Objeto   *string                               `json:"objeto,omitempty"`
	} `json:"vinculo"`
}
type RecCompletaPesquisadaAtivacaoDadosJornada0 struct {
	Txid TxId `json:"txid"`
}
type RecCompletaPesquisada_Ativacao_DadosJornada struct{ union json.RawMessage }
type RecCompletaPesquisadaAtivacaoTipoJornada string
type RecCompletaPesquisadaAtualizacaoStatus string
type RecCompletaPesquisadaCalendarioPeriodicidade string
type RecCompletaPesquisadaEncerramento0 struct {
	Rejeicao *struct {
		Codigo    RecCompletaPesquisadaEncerramento0RejeicaoCodigo `json:"codigo"`
		Descricao string                                           `json:"descricao"`
	} `json:"rejeicao,omitempty"`
}
type RecCompletaPesquisadaEncerramento0RejeicaoCodigo string
type RecCompletaPesquisadaEncerramento1 struct {
	Cancelamento *struct {
		Codigo      RecCompletaPesquisadaEncerramento1CancelamentoCodigo      `json:"codigo"`
		Descricao   string                                                    `json:"descricao"`
		Solicitante RecCompletaPesquisadaEncerramento1CancelamentoSolicitante `json:"solicitante"`
	} `json:"cancelamento,omitempty"`
}
type RecCompletaPesquisadaEncerramento1CancelamentoCodigo string
type RecCompletaPesquisadaEncerramento1CancelamentoSolicitante string
type RecCompletaPesquisada_Encerramento struct{ union json.RawMessage }
type RecCompletaPesquisada_Pagador struct {
	CodMun           *string `json:"codMun,omitempty"`
	IspbParticipante *string `json:"ispbParticipante,omitempty"`
	union            json.RawMessage
}
type RecCompletaPesquisadaPoliticaRetentativa string
type RecCompletaPesquisada_Recebedor struct {
	Convenio *string `json:"convenio,omitempty"`
	union    json.RawMessage
}
type RecCompletaPesquisadaStatus string
type RecCompletaPesquisada_Vinculo_Devedor struct{ union json.RawMessage }
type RecConfiguracao struct {
	PoliticaRetentativa RecConfiguracaoPoliticaRetentativa `json:"politicaRetentativa"`
}
type RecConfiguracaoPoliticaRetentativa string
type RecEncerramento struct {
	Encerramento *RecEncerramento_Encerramento `json:"encerramento,omitempty"`
}
type RecEncerramentoEncerramento0 struct {
	Rejeicao *struct {
		Codigo    RecEncerramentoEncerramento0RejeicaoCodigo `json:"codigo"`
		Descricao string                                     `json:"descricao"`
	} `json:"rejeicao,omitempty"`
}
type RecEncerramentoEncerramento0RejeicaoCodigo string
type RecEncerramentoEncerramento1 struct {
	Cancelamento *struct {
		Codigo      RecEncerramentoEncerramento1CancelamentoCodigo      `json:"codigo"`
		Descricao   string                                              `json:"descricao"`
		Solicitante RecEncerramentoEncerramento1CancelamentoSolicitante `json:"solicitante"`
	} `json:"cancelamento,omitempty"`
}
type RecEncerramentoEncerramento1CancelamentoCodigo string
type RecEncerramentoEncerramento1CancelamentoSolicitante string
type RecEncerramento_Encerramento struct{ union json.RawMessage }
type RecGerada struct {
	Ativacao *struct {
		DadosJornada *RecGerada_Ativacao_DadosJornada `json:"dadosJornada,omitempty"`
		TipoJornada  RecGeradaAtivacaoTipoJornada     `json:"tipoJornada"`
	} `json:"ativacao,omitempty"`
	Atualizacao []struct {
		Data   time.Time                  `json:"data"`
		Status RecGeradaAtualizacaoStatus `json:"status"`
	} `json:"atualizacao"`
	Calendario struct {
		DataFinal     *openapi_types.Date              `json:"dataFinal,omitempty"`
		DataInicial   openapi_types.Date               `json:"dataInicial"`
		Periodicidade RecGeradaCalendarioPeriodicidade `json:"periodicidade"`
	} `json:"calendario"`
	Encerramento *RecGerada_Encerramento     `json:"encerramento,omitempty"`
	IdRec        RecId                       `json:"idRec"`
	Loc          *PayloadLocationRecCompleta `json:"loc,omitempty"`
	Recebedor    RecGerada_Recebedor         `json:"recebedor"`
	Status       RecGeradaStatus             `json:"status"`
	Valor        *struct {
		ValorMinimoRecebedor *string `json:"valorMinimoRecebedor,omitempty"`
		ValorRec             *string `json:"valorRec,omitempty"`
	} `json:"valor,omitempty"`
	Vinculo struct {
		Contrato string                    `json:"contrato"`
		Devedor  RecGerada_Vinculo_Devedor `json:"devedor"`
		Objeto   *string                   `json:"objeto,omitempty"`
	} `json:"vinculo"`
}
type RecGeradaAtivacaoDadosJornada0 struct {
	Txid TxId `json:"txid"`
}
type RecGerada_Ativacao_DadosJornada struct{ union json.RawMessage }
type RecGeradaAtivacaoTipoJornada string
type RecGeradaAtualizacaoStatus string
type RecGeradaCalendarioPeriodicidade string
type RecGeradaEncerramento0 struct {
	Rejeicao *struct {
		Codigo    RecGeradaEncerramento0RejeicaoCodigo `json:"codigo"`
		Descricao string                               `json:"descricao"`
	} `json:"rejeicao,omitempty"`
}
type RecGeradaEncerramento0RejeicaoCodigo string
type RecGeradaEncerramento1 struct {
	Cancelamento *struct {
		Codigo      RecGeradaEncerramento1CancelamentoCodigo      `json:"codigo"`
		Descricao   string                                        `json:"descricao"`
		Solicitante RecGeradaEncerramento1CancelamentoSolicitante `json:"solicitante"`
	} `json:"cancelamento,omitempty"`
}
type RecGeradaEncerramento1CancelamentoCodigo string
type RecGeradaEncerramento1CancelamentoSolicitante string
type RecGerada_Encerramento struct{ union json.RawMessage }
type RecGerada_Recebedor struct {
	Convenio *string `json:"convenio,omitempty"`
	union    json.RawMessage
}
type RecGeradaStatus string
type RecGerada_Vinculo_Devedor struct{ union json.RawMessage }
type RecId = string
type RecNotification struct {
	Ativacao *struct {
		DadosJornada *RecNotification_Ativacao_DadosJornada `json:"dadosJornada,omitempty"`
		TipoJornada  RecNotificationAtivacaoTipoJornada     `json:"tipoJornada"`
	} `json:"ativacao,omitempty"`
	Atualizacao []struct {
		Data   time.Time                        `json:"data"`
		Status RecNotificationAtualizacaoStatus `json:"status"`
	} `json:"atualizacao"`
	Encerramento *RecNotification_Encerramento `json:"encerramento,omitempty"`
	IdRec        RecId                         `json:"idRec"`
	Status       RecNotificationStatus         `json:"status"`
}
type RecNotificationAtivacaoDadosJornada0 struct {
	Txid TxId `json:"txid"`
}
type RecNotification_Ativacao_DadosJornada struct{ union json.RawMessage }
type RecNotificationAtivacaoTipoJornada string
type RecNotificationAtualizacaoStatus string
type RecNotificationEncerramento0 struct {
	Rejeicao *struct {
		Codigo    RecNotificationEncerramento0RejeicaoCodigo `json:"codigo"`
		Descricao string                                     `json:"descricao"`
	} `json:"rejeicao,omitempty"`
}
type RecNotificationEncerramento0RejeicaoCodigo string
type RecNotificationEncerramento1 struct {
	Cancelamento *struct {
		Codigo      RecNotificationEncerramento1CancelamentoCodigo      `json:"codigo"`
		Descricao   string                                              `json:"descricao"`
		Solicitante RecNotificationEncerramento1CancelamentoSolicitante `json:"solicitante"`
	} `json:"cancelamento,omitempty"`
}
type RecNotificationEncerramento1CancelamentoCodigo string
type RecNotificationEncerramento1CancelamentoSolicitante string
type RecNotification_Encerramento struct{ union json.RawMessage }
type RecNotificationStatus string
type RecPayload struct {
	Atualizacao []struct {
		Data   time.Time                   `json:"data"`
		Status RecPayloadAtualizacaoStatus `json:"status"`
	} `json:"atualizacao"`
	Calendario struct {
		DataFinal     *openapi_types.Date               `json:"dataFinal,omitempty"`
		DataInicial   openapi_types.Date                `json:"dataInicial"`
		Periodicidade RecPayloadCalendarioPeriodicidade `json:"periodicidade"`
	} `json:"calendario"`
	IdRec               RecId                         `json:"idRec"`
	PoliticaRetentativa RecPayloadPoliticaRetentativa `json:"politicaRetentativa"`
	Recebedor           RecPayload_Recebedor          `json:"recebedor"`
	Valor               *struct {
		ValorMinimoRecebedor *string `json:"valorMinimoRecebedor,omitempty"`
		ValorRec             *string `json:"valorRec,omitempty"`
	} `json:"valor,omitempty"`
	Vinculo struct {
		Contrato string                     `json:"contrato"`
		Devedor  RecPayload_Vinculo_Devedor `json:"devedor"`
		Objeto   *string                    `json:"objeto,omitempty"`
	} `json:"vinculo"`
}
type RecPayloadAtualizacaoStatus string
type RecPayloadCalendarioPeriodicidade string
type RecPayloadPoliticaRetentativa string
type RecPayload_Recebedor struct {
	IspbParticipante string `json:"ispbParticipante"`
	union            json.RawMessage
}
type RecPayload_Vinculo_Devedor struct{ union json.RawMessage }
type RecRevisada struct {
	Ativacao *struct {
		DadosJornada *RecRevisada_Ativacao_DadosJornada `json:"dadosJornada,omitempty"`
	} `json:"ativacao,omitempty"`
	Calendario *struct {
		DataInicial *openapi_types.Date `json:"dataInicial,omitempty"`
	} `json:"calendario,omitempty"`
	Loc     *PayloadLocationRecId `json:"loc,omitempty"`
	Status  *RecRevisadaStatus    `json:"status,omitempty"`
	Vinculo *struct {
		Devedor *RecRevisada_Vinculo_Devedor `json:"devedor,omitempty"`
	} `json:"vinculo,omitempty"`
}
type RecRevisadaAtivacaoDadosJornada0 struct {
	Txid TxId `json:"txid"`
}
type RecRevisada_Ativacao_DadosJornada struct{ union json.RawMessage }
type RecRevisadaStatus string
type RecRevisadaVinculoDevedor0 struct {
	Nome string `json:"nome"`
}
type RecRevisadaVinculoDevedor1 struct {
	Nome string `json:"nome"`
}
type RecRevisada_Vinculo_Devedor struct{ union json.RawMessage }
type RecSolicitada struct {
	Ativacao *struct {
		DadosJornada *RecSolicitada_Ativacao_DadosJornada `json:"dadosJornada,omitempty"`
	} `json:"ativacao,omitempty"`
	Calendario struct {
		DataFinal     *openapi_types.Date                  `json:"dataFinal,omitempty"`
		DataInicial   openapi_types.Date                   `json:"dataInicial"`
		Periodicidade RecSolicitadaCalendarioPeriodicidade `json:"periodicidade"`
	} `json:"calendario"`
	Loc                 *PayloadLocationRecId            `json:"loc,omitempty"`
	PoliticaRetentativa RecSolicitadaPoliticaRetentativa `json:"politicaRetentativa"`
	Recebedor           *struct {
		Convenio *string `json:"convenio,omitempty"`
	} `json:"recebedor,omitempty"`
	Valor *struct {
		ValorMinimoRecebedor *string `json:"valorMinimoRecebedor,omitempty"`
		ValorRec             *string `json:"valorRec,omitempty"`
	} `json:"valor,omitempty"`
	Vinculo struct {
		Contrato string                        `json:"contrato"`
		Devedor  RecSolicitada_Vinculo_Devedor `json:"devedor"`
		Objeto   *string                       `json:"objeto,omitempty"`
	} `json:"vinculo"`
}
type RecSolicitadaAtivacaoDadosJornada0 struct {
	Txid TxId `json:"txid"`
}
type RecSolicitada_Ativacao_DadosJornada struct{ union json.RawMessage }
type RecSolicitadaCalendarioPeriodicidade string
type RecSolicitadaPoliticaRetentativa string
type RecSolicitada_Vinculo_Devedor struct{ union json.RawMessage }
type RecStatus struct {
	Status RecStatusStatus `json:"status"`
}
type RecStatusStatus string
type RecsConsultadas struct {
	Parametros ParametrosConsultaRec   `json:"parametros"`
	Recs       []RecCompletaPesquisada `json:"recs"`
}
type Revisao = int32
type SolicRecAtualizacao struct {
	Atualizacao []struct {
		Data   time.Time                            `json:"data"`
		Status SolicRecAtualizacaoAtualizacaoStatus `json:"status"`
	} `json:"atualizacao"`
}
type SolicRecAtualizacaoAtualizacaoStatus string
type SolicRecBase struct {
	Calendario struct {
		DataExpiracaoSolicitacao time.Time `json:"dataExpiracaoSolicitacao"`
	} `json:"calendario"`
	Destinatario SolicRecBase_Destinatario `json:"destinatario"`
	IdRec        RecId                     `json:"idRec"`
}
type SolicRecBase_Destinatario struct {
	Agencia          *string `json:"agencia,omitempty"`
	Conta            string  `json:"conta"`
	IspbParticipante string  `json:"ispbParticipante"`
	union            json.RawMessage
}
type SolicRecCompleta struct {
	Atualizacao []struct {
		Data   time.Time                         `json:"data"`
		Status SolicRecCompletaAtualizacaoStatus `json:"status"`
	} `json:"atualizacao"`
	Calendario struct {
		DataExpiracaoSolicitacao time.Time `json:"dataExpiracaoSolicitacao"`
	} `json:"calendario"`
	Destinatario SolicRecCompleta_Destinatario `json:"destinatario"`
	Encerramento *struct {
		Rejeicao *struct {
			Motivo SolicRecCompletaEncerramentoRejeicaoMotivo `json:"motivo"`
		} `json:"rejeicao,omitempty"`
	} `json:"encerramento,omitempty"`
	IdRec      RecId                  `json:"idRec"`
	IdSolicRec string                 `json:"idSolicRec"`
	RecPayload *RecPayload            `json:"recPayload,omitempty"`
	Status     SolicRecCompletaStatus `json:"status"`
}
type SolicRecCompletaAtualizacaoStatus string
type SolicRecCompleta_Destinatario struct {
	Agencia          *string `json:"agencia,omitempty"`
	Conta            string  `json:"conta"`
	IspbParticipante string  `json:"ispbParticipante"`
	union            json.RawMessage
}
type SolicRecCompletaEncerramentoRejeicaoMotivo string
type SolicRecCompletaStatus string
type SolicRecEncerramento struct {
	Encerramento *struct {
		Rejeicao *struct {
			Motivo SolicRecEncerramentoEncerramentoRejeicaoMotivo `json:"motivo"`
		} `json:"rejeicao,omitempty"`
	} `json:"encerramento,omitempty"`
}
type SolicRecEncerramentoEncerramentoRejeicaoMotivo string
type SolicRecId struct {
	IdSolicRec string `json:"idSolicRec"`
}
type SolicRecRevisada struct {
	Status SolicRecRevisadaStatus `json:"status"`
}
type SolicRecRevisadaStatus string
type SolicRecSolicitada = SolicRecBase
type SolicRecStatus struct {
	Status SolicRecStatusStatus `json:"status"`
}
type SolicRecStatusStatus string
type TxId = string
type Violacao struct {
	Propriedade *string `json:"propriedade,omitempty"`
	Razao       *string `json:"razao,omitempty"`
	Valor       *string `json:"valor,omitempty"`
}
type WebhookCobRCompleto struct {
	Criacao    *time.Time `json:"criacao,omitempty"`
	WebhookUrl string     `json:"webhookUrl"`
}
type WebhookCobRSolicitado struct {
	WebhookUrl string `json:"webhookUrl"`
}
type WebhookCompleto struct {
	Cnpj       string     `json:"cnpj"`
	Criacao    *time.Time `json:"criacao,omitempty"`
	WebhookUrl string     `json:"webhookUrl"`
}
type WebhookRecBase struct {
	WebhookUrl string `json:"webhookUrl"`
}
type WebhookRecCompleto struct {
	Criacao    *time.Time `json:"criacao,omitempty"`
	WebhookUrl string     `json:"webhookUrl"`
}
type WebhookRecSolicitado = WebhookRecBase
type WebhookSolicitado struct {
	WebhookUrl string `json:"webhookUrl"`
}
type WebhooksConsultados struct {
	Parametros *ParametrosConsultaWebhooks `json:"parametros,omitempty"`
	Webhooks   []WebhookCompleto           `json:"webhooks"`
}
type WebhooksRecConsultados struct {
	Parametros  *ParametrosConsultaWebhooks `json:"parametros,omitempty"`
	Webhooksrec []WebhookRecCompleto        `json:"webhooksrec"`
}
type ItensPorPagina = int32
type PaginaAtual = int32
type AcessoNegado = Problema
type NaoEncontrado = Problema
type RequisicaoInvalida = Problema
type ServicoIndisponivel = Problema
type CobBody = CobSolicitada
type CobBodyRevisada = CobRevisada
type CobRBody = CobRSolicitada
type CobRBodyRevisada = CobRRevisada
type CobVBody = CobVSolicitada
type CobVBodyRevisada = CobVRevisada
type DevolucaoBody = DevolucaoSolicitada
type LoteCobVBody struct {
	Cobsv []struct {
		Calendario     *CobDataDeVencimento        `json:"calendario,omitempty"`
		Chave          *string                     `json:"chave,omitempty"`
		Devedor        *LoteCobVBody_Cobsv_Devedor `json:"devedor,omitempty"`
		InfoAdicionais *[]struct {
			Nome  string `json:"nome"`
			Valor string `json:"valor"`
		} `json:"infoAdicionais,omitempty"`
		Loc                *PayloadLocationCob `json:"loc,omitempty"`
		SolicitacaoPagador *string             `json:"solicitacaoPagador,omitempty"`
		Txid               TxId                `json:"txid"`
		Valor              *struct {
			Abatimento *struct {
				Modalidade int32  `json:"modalidade"`
				ValorPerc  string `json:"valorPerc"`
			} `json:"abatimento,omitempty"`
			Desconto *LoteCobVBody_Cobsv_Valor_Desconto `json:"desconto,omitempty"`
			Juros    *struct {
				Modalidade int32  `json:"modalidade"`
				ValorPerc  string `json:"valorPerc"`
			} `json:"juros,omitempty"`
			Multa *struct {
				Modalidade int32  `json:"modalidade"`
				ValorPerc  string `json:"valorPerc"`
			} `json:"multa,omitempty"`
			Original string `json:"original"`
		} `json:"valor,omitempty"`
	} `json:"cobsv"`
	Descricao string `json:"descricao"`
}
type LoteCobVBody_Cobsv_Devedor struct {
	Cep        *string `json:"cep,omitempty"`
	Cidade     *string `json:"cidade,omitempty"`
	Email      *string `json:"email,omitempty"`
	Logradouro *string `json:"logradouro,omitempty"`
	Uf         *string `json:"uf,omitempty"`
	union      json.RawMessage
}
type LoteCobVBodyCobsvValorDesconto0 struct {
	DescontoDataFixa *[]struct {
		Data      openapi_types.Date `json:"data"`
		ValorPerc string             `json:"valorPerc"`
	} `json:"descontoDataFixa,omitempty"`
}
type LoteCobVBodyCobsvValorDesconto1 struct {
	ValorPerc string `json:"valorPerc"`
}
type LoteCobVBody_Cobsv_Valor_Desconto struct {
	Modalidade int32 `json:"modalidade"`
	union      json.RawMessage
}
type LoteCobVBodyRevisado struct {
	Cobsv *[]struct {
		Calendario     *CobDataDeVencimento                `json:"calendario,omitempty"`
		Chave          *string                             `json:"chave,omitempty"`
		Devedor        *LoteCobVBodyRevisado_Cobsv_Devedor `json:"devedor,omitempty"`
		InfoAdicionais *[]struct {
			Nome  string `json:"nome"`
			Valor string `json:"valor"`
		} `json:"infoAdicionais,omitempty"`
		Loc                *PayloadLocationCob              `json:"loc,omitempty"`
		SolicitacaoPagador *string                          `json:"solicitacaoPagador,omitempty"`
		Status             *LoteCobVBodyRevisadoCobsvStatus `json:"status,omitempty"`
		Txid               TxId                             `json:"txid"`
		Valor              *CobVValor                       `json:"valor,omitempty"`
	} `json:"cobsv,omitempty"`
	Descricao *string `json:"descricao,omitempty"`
}
type LoteCobVBodyRevisado_Cobsv_Devedor struct {
	Cep        *string `json:"cep,omitempty"`
	Cidade     *string `json:"cidade,omitempty"`
	Email      *string `json:"email,omitempty"`
	Logradouro *string `json:"logradouro,omitempty"`
	Uf         *string `json:"uf,omitempty"`
	union      json.RawMessage
}
type LoteCobVBodyRevisadoCobsvStatus string
type PayloadLocationBody = PayloadLocationSolicitada
type PayloadLocationRecBody = PayloadLocationRecSolicitada
type RecBody = RecSolicitada
type RecBodyRevisada = RecRevisada
type SolicRecBody = SolicRecSolicitada
type SolicRecBodyRevisada = SolicRecRevisada
type WebhookCobRBody struct {
	Cobsr *[]CobRNotification `json:"cobsr,omitempty"`
}
type WebhookCobRConfigBody = WebhookCobRSolicitado
type WebhookConfigBody = WebhookSolicitado
type WebhookPixBody struct {
	Pix *[]Pix `json:"pix,omitempty"`
}
type WebhookRecBody struct {
	Recs *[]RecNotification `json:"recs,omitempty"`
}
type WebhookRecConfigBody = WebhookRecSolicitado
type GetCobParams struct {
	Inicio                  Inicio          `form:"inicio" json:"inicio"`
	Fim                     Fim             `form:"fim" json:"fim"`
	Cpf                     *string         `form:"cpf,omitempty" json:"cpf,omitempty"`
	Cnpj                    *string         `form:"cnpj,omitempty" json:"cnpj,omitempty"`
	LocationPresente        *bool           `form:"locationPresente,omitempty" json:"locationPresente,omitempty"`
	Status                  *string         `form:"status,omitempty" json:"status,omitempty"`
	PaginacaoPaginaAtual    *PaginaAtual    `form:"paginacao.paginaAtual,omitempty" json:"paginacao.paginaAtual,omitempty"`
	PaginacaoItensPorPagina *ItensPorPagina `form:"paginacao.itensPorPagina,omitempty" json:"paginacao.itensPorPagina,omitempty"`
}
type GetCobTxidParams struct {
	Revisao *Revisao `form:"revisao,omitempty" json:"revisao,omitempty"`
}
type GetCobrParams struct {
	Inicio                  Inicio          `form:"inicio" json:"inicio"`
	Fim                     Fim             `form:"fim" json:"fim"`
	IdRec                   *string         `form:"idRec,omitempty" json:"idRec,omitempty"`
	Cpf                     *string         `form:"cpf,omitempty" json:"cpf,omitempty"`
	Cnpj                    *string         `form:"cnpj,omitempty" json:"cnpj,omitempty"`
	Status                  *string         `form:"status,omitempty" json:"status,omitempty"`
	Convenio                *string         `form:"convenio,omitempty" json:"convenio,omitempty"`
	PaginacaoPaginaAtual    *PaginaAtual    `form:"paginacao.paginaAtual,omitempty" json:"paginacao.paginaAtual,omitempty"`
	PaginacaoItensPorPagina *ItensPorPagina `form:"paginacao.itensPorPagina,omitempty" json:"paginacao.itensPorPagina,omitempty"`
}
type PostCobrTxidRetentativaData201JSONResponseBodyAtualizacaoStatus string
type PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0 struct {
	Cancelamento *struct {
		Codigo      PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigo      `json:"codigo"`
		Descricao   string                                                                             `json:"descricao"`
		Solicitante PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitante `json:"solicitante"`
	} `json:"cancelamento,omitempty"`
}
type PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoCodigo string
type PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0CancelamentoSolicitante string
type PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1 struct {
	Rejeicao *struct {
		Codigo    PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo `json:"codigo"`
		Descricao string                                                                    `json:"descricao"`
	} `json:"rejeicao,omitempty"`
}
type PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1RejeicaoCodigo string
type PostCobrTxidRetentativaData201JSONResponseBody_Encerramento struct{ union json.RawMessage }
type PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor struct{ union json.RawMessage }
type PostCobrTxidRetentativaData201JSONResponseBodyPoliticaRetentativa string
type PostCobrTxidRetentativaData201JSONResponseBodyStatus string
type PostCobrTxidRetentativaData201JSONResponseBodyTentativasAtualizacaoStatus string
type PostCobrTxidRetentativaData201JSONResponseBodyTentativasRejeicaoCodigo string
type PostCobrTxidRetentativaData201JSONResponseBodyTentativasStatus string
type PostCobrTxidRetentativaData201JSONResponseBodyTentativasTipo string
type GetCobvParams struct {
	Inicio                  Inicio          `form:"inicio" json:"inicio"`
	Fim                     Fim             `form:"fim" json:"fim"`
	Cpf                     *string         `form:"cpf,omitempty" json:"cpf,omitempty"`
	Cnpj                    *string         `form:"cnpj,omitempty" json:"cnpj,omitempty"`
	LocationPresente        *bool           `form:"locationPresente,omitempty" json:"locationPresente,omitempty"`
	Status                  *string         `form:"status,omitempty" json:"status,omitempty"`
	LoteCobVId              *int32          `form:"loteCobVId,omitempty" json:"loteCobVId,omitempty"`
	PaginacaoPaginaAtual    *PaginaAtual    `form:"paginacao.paginaAtual,omitempty" json:"paginacao.paginaAtual,omitempty"`
	PaginacaoItensPorPagina *ItensPorPagina `form:"paginacao.itensPorPagina,omitempty" json:"paginacao.itensPorPagina,omitempty"`
}
type GetCobvPixUrlAccessTokenParams struct {
	CodMun *string             `form:"codMun,omitempty" json:"codMun,omitempty"`
	DPP    *openapi_types.Date `form:"DPP,omitempty" json:"DPP,omitempty"`
}
type GetCobvTxidParams struct {
	Revisao *Revisao `form:"revisao,omitempty" json:"revisao,omitempty"`
}
type GetLocParams struct {
	Inicio                  Inicio               `form:"inicio" json:"inicio"`
	Fim                     Fim                  `form:"fim" json:"fim"`
	TxIdPresente            *bool                `form:"txIdPresente,omitempty" json:"txIdPresente,omitempty"`
	TipoCob                 *GetLocParamsTipoCob `form:"tipoCob,omitempty" json:"tipoCob,omitempty"`
	PaginacaoPaginaAtual    *PaginaAtual         `form:"paginacao.paginaAtual,omitempty" json:"paginacao.paginaAtual,omitempty"`
	PaginacaoItensPorPagina *ItensPorPagina      `form:"paginacao.itensPorPagina,omitempty" json:"paginacao.itensPorPagina,omitempty"`
}
type GetLocParamsTipoCob string
type GetLocrecParams struct {
	Inicio                  Inicio          `form:"inicio" json:"inicio"`
	Fim                     Fim             `form:"fim" json:"fim"`
	IdRecPresente           *bool           `form:"idRecPresente,omitempty" json:"idRecPresente,omitempty"`
	Convenio                *string         `form:"convenio,omitempty" json:"convenio,omitempty"`
	PaginacaoPaginaAtual    *PaginaAtual    `form:"paginacao.paginaAtual,omitempty" json:"paginacao.paginaAtual,omitempty"`
	PaginacaoItensPorPagina *ItensPorPagina `form:"paginacao.itensPorPagina,omitempty" json:"paginacao.itensPorPagina,omitempty"`
}
type GetLotecobvParams struct {
	Inicio                  Inicio          `form:"inicio" json:"inicio"`
	Fim                     Fim             `form:"fim" json:"fim"`
	PaginacaoPaginaAtual    *PaginaAtual    `form:"paginacao.paginaAtual,omitempty" json:"paginacao.paginaAtual,omitempty"`
	PaginacaoItensPorPagina *ItensPorPagina `form:"paginacao.itensPorPagina,omitempty" json:"paginacao.itensPorPagina,omitempty"`
}
type PatchLotecobvIdJSONBody struct {
	Cobsv *[]struct {
		Calendario     *CobDataDeVencimento                   `json:"calendario,omitempty"`
		Chave          *string                                `json:"chave,omitempty"`
		Devedor        *PatchLotecobvIdJSONBody_Cobsv_Devedor `json:"devedor,omitempty"`
		InfoAdicionais *[]struct {
			Nome  string `json:"nome"`
			Valor string `json:"valor"`
		} `json:"infoAdicionais,omitempty"`
		Loc                *PayloadLocationCob                 `json:"loc,omitempty"`
		SolicitacaoPagador *string                             `json:"solicitacaoPagador,omitempty"`
		Status             *PatchLotecobvIdJSONBodyCobsvStatus `json:"status,omitempty"`
		Txid               TxId                                `json:"txid"`
		Valor              *CobVValor                          `json:"valor,omitempty"`
	} `json:"cobsv,omitempty"`
	Descricao *string `json:"descricao,omitempty"`
}
type PatchLotecobvIdJSONBody_Cobsv_Devedor struct {
	Cep        *string `json:"cep,omitempty"`
	Cidade     *string `json:"cidade,omitempty"`
	Email      *string `json:"email,omitempty"`
	Logradouro *string `json:"logradouro,omitempty"`
	Uf         *string `json:"uf,omitempty"`
	union      json.RawMessage
}
type PatchLotecobvIdJSONBodyCobsvStatus string
type PutLotecobvIdJSONBody struct {
	Cobsv []struct {
		Calendario     *CobDataDeVencimento                 `json:"calendario,omitempty"`
		Chave          *string                              `json:"chave,omitempty"`
		Devedor        *PutLotecobvIdJSONBody_Cobsv_Devedor `json:"devedor,omitempty"`
		InfoAdicionais *[]struct {
			Nome  string `json:"nome"`
			Valor string `json:"valor"`
		} `json:"infoAdicionais,omitempty"`
		Loc                *PayloadLocationCob `json:"loc,omitempty"`
		SolicitacaoPagador *string             `json:"solicitacaoPagador,omitempty"`
		Txid               TxId                `json:"txid"`
		Valor              *struct {
			Abatimento *struct {
				Modalidade int32  `json:"modalidade"`
				ValorPerc  string `json:"valorPerc"`
			} `json:"abatimento,omitempty"`
			Desconto *PutLotecobvIdJSONBody_Cobsv_Valor_Desconto `json:"desconto,omitempty"`
			Juros    *struct {
				Modalidade int32  `json:"modalidade"`
				ValorPerc  string `json:"valorPerc"`
			} `json:"juros,omitempty"`
			Multa *struct {
				Modalidade int32  `json:"modalidade"`
				ValorPerc  string `json:"valorPerc"`
			} `json:"multa,omitempty"`
			Original string `json:"original"`
		} `json:"valor,omitempty"`
	} `json:"cobsv"`
	Descricao string `json:"descricao"`
}
type PutLotecobvIdJSONBody_Cobsv_Devedor struct {
	Cep        *string `json:"cep,omitempty"`
	Cidade     *string `json:"cidade,omitempty"`
	Email      *string `json:"email,omitempty"`
	Logradouro *string `json:"logradouro,omitempty"`
	Uf         *string `json:"uf,omitempty"`
	union      json.RawMessage
}
type PutLotecobvIdJSONBodyCobsvValorDesconto0 struct {
	DescontoDataFixa *[]struct {
		Data      openapi_types.Date `json:"data"`
		ValorPerc string             `json:"valorPerc"`
	} `json:"descontoDataFixa,omitempty"`
}
type PutLotecobvIdJSONBodyCobsvValorDesconto1 struct {
	ValorPerc string `json:"valorPerc"`
}
type PutLotecobvIdJSONBody_Cobsv_Valor_Desconto struct {
	Modalidade int32 `json:"modalidade"`
	union      json.RawMessage
}
type GetPixParams struct {
	Inicio                  Inicio          `form:"inicio" json:"inicio"`
	Fim                     Fim             `form:"fim" json:"fim"`
	Txid                    *string         `form:"txid,omitempty" json:"txid,omitempty"`
	TxIdPresente            *bool           `form:"txIdPresente,omitempty" json:"txIdPresente,omitempty"`
	DevolucaoPresente       *bool           `form:"devolucaoPresente,omitempty" json:"devolucaoPresente,omitempty"`
	FinalidadeMED           *bool           `form:"finalidadeMED,omitempty" json:"finalidadeMED,omitempty"`
	Cpf                     *string         `form:"cpf,omitempty" json:"cpf,omitempty"`
	Cnpj                    *string         `form:"cnpj,omitempty" json:"cnpj,omitempty"`
	PaginacaoPaginaAtual    *PaginaAtual    `form:"paginacao.paginaAtual,omitempty" json:"paginacao.paginaAtual,omitempty"`
	PaginacaoItensPorPagina *ItensPorPagina `form:"paginacao.itensPorPagina,omitempty" json:"paginacao.itensPorPagina,omitempty"`
}
type GetRecParams struct {
	Inicio                  Inicio          `form:"inicio" json:"inicio"`
	Fim                     Fim             `form:"fim" json:"fim"`
	Cpf                     *string         `form:"cpf,omitempty" json:"cpf,omitempty"`
	Cnpj                    *string         `form:"cnpj,omitempty" json:"cnpj,omitempty"`
	LocationPresente        *bool           `form:"locationPresente,omitempty" json:"locationPresente,omitempty"`
	Status                  *string         `form:"status,omitempty" json:"status,omitempty"`
	Convenio                *string         `form:"convenio,omitempty" json:"convenio,omitempty"`
	PaginacaoPaginaAtual    *PaginaAtual    `form:"paginacao.paginaAtual,omitempty" json:"paginacao.paginaAtual,omitempty"`
	PaginacaoItensPorPagina *ItensPorPagina `form:"paginacao.itensPorPagina,omitempty" json:"paginacao.itensPorPagina,omitempty"`
}
type GetRecIdRecParams struct {
	Txid *string `form:"txid,omitempty" json:"txid,omitempty"`
}
type GetWebhookParams struct {
	Inicio                  *Inicio         `form:"inicio,omitempty" json:"inicio,omitempty"`
	Fim                     *Fim            `form:"fim,omitempty" json:"fim,omitempty"`
	PaginacaoPaginaAtual    *PaginaAtual    `form:"paginacao.paginaAtual,omitempty" json:"paginacao.paginaAtual,omitempty"`
	PaginacaoItensPorPagina *ItensPorPagina `form:"paginacao.itensPorPagina,omitempty" json:"paginacao.itensPorPagina,omitempty"`
}
type ListaPixJSONBody struct {
	Pix *[]Pix `json:"pix,omitempty"`
}
type CobrJSONBody struct {
	Cobsr *[]CobRNotification `json:"cobsr,omitempty"`
}
type RecJSONBody struct {
	Recs *[]RecNotification `json:"recs,omitempty"`
}
type PostCobJSONRequestBody = CobSolicitada
type PatchCobTxidJSONRequestBody = CobRevisada
type PutCobTxidJSONRequestBody = CobSolicitada
type PostCobrJSONRequestBody = CobRSolicitada
type PatchCobrTxidJSONRequestBody = CobRRevisada
type PutCobrTxidJSONRequestBody = CobRSolicitada
type PatchCobvTxidJSONRequestBody = CobVRevisada
type PutCobvTxidJSONRequestBody = CobVSolicitada
type PostLocJSONRequestBody = PayloadLocationSolicitada
type PatchLotecobvIdJSONRequestBody PatchLotecobvIdJSONBody
type PutLotecobvIdJSONRequestBody PutLotecobvIdJSONBody
type PutPixE2eidDevolucaoIdJSONRequestBody = DevolucaoSolicitada
type PostRecJSONRequestBody = RecSolicitada
type PatchRecIdRecJSONRequestBody = RecRevisada
type PostSolicrecJSONRequestBody = SolicRecSolicitada
type PatchSolicrecIdSolicRecJSONRequestBody = SolicRecRevisada
type PutWebhookChaveJSONRequestBody = WebhookSolicitado
type PutWebhookcobrJSONRequestBody = WebhookCobRSolicitado
type PutWebhookrecJSONRequestBody = WebhookRecSolicitado
type ListaPixJSONRequestBody ListaPixJSONBody
type CobrJSONRequestBody CobrJSONBody
type RecJSONRequestBody RecJSONBody

func (t CobCompleta_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobCompleta_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobCompleta_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobCompleta_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobCompleta_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobCompleta_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobCompleta_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobCompleta_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobCompleta_Pix_ComponentesValor) AsPixValorOriginal() (PixValorOriginal, error) {
	var body PixValorOriginal
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobCompleta_Pix_ComponentesValor) FromPixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobCompleta_Pix_ComponentesValor) MergePixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobCompleta_Pix_ComponentesValor) AsPixValorSaque() (PixValorSaque, error) {
	var body PixValorSaque
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobCompleta_Pix_ComponentesValor) FromPixValorSaque(v PixValorSaque) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobCompleta_Pix_ComponentesValor) MergePixValorSaque(v PixValorSaque) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobCompleta_Pix_ComponentesValor) AsPixValorTroco() (PixValorTroco, error) {
	var body PixValorTroco
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobCompleta_Pix_ComponentesValor) FromPixValorTroco(v PixValorTroco) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobCompleta_Pix_ComponentesValor) MergePixValorTroco(v PixValorTroco) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobCompleta_Pix_ComponentesValor) AsPixValorJuros() (PixValorJuros, error) {
	var body PixValorJuros
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobCompleta_Pix_ComponentesValor) FromPixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobCompleta_Pix_ComponentesValor) MergePixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobCompleta_Pix_ComponentesValor) AsPixValorMulta() (PixValorMulta, error) {
	var body PixValorMulta
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobCompleta_Pix_ComponentesValor) FromPixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobCompleta_Pix_ComponentesValor) MergePixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobCompleta_Pix_ComponentesValor) AsPixValorAbatimento() (PixValorAbatimento, error) {
	var body PixValorAbatimento
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobCompleta_Pix_ComponentesValor) FromPixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobCompleta_Pix_ComponentesValor) MergePixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobCompleta_Pix_ComponentesValor) AsPixValorDesconto() (PixValorDesconto, error) {
	var body PixValorDesconto
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobCompleta_Pix_ComponentesValor) FromPixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobCompleta_Pix_ComponentesValor) MergePixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobCompleta_Pix_ComponentesValor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobCompleta_Pix_ComponentesValor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobCompleta_Valor_Retirada) AsCobCompletaValorRetirada0() (CobCompletaValorRetirada0, error) {
	var body CobCompletaValorRetirada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobCompleta_Valor_Retirada) FromCobCompletaValorRetirada0(v CobCompletaValorRetirada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobCompleta_Valor_Retirada) MergeCobCompletaValorRetirada0(v CobCompletaValorRetirada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobCompleta_Valor_Retirada) AsCobCompletaValorRetirada1() (CobCompletaValorRetirada1, error) {
	var body CobCompletaValorRetirada1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobCompleta_Valor_Retirada) FromCobCompletaValorRetirada1(v CobCompletaValorRetirada1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobCompleta_Valor_Retirada) MergeCobCompletaValorRetirada1(v CobCompletaValorRetirada1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobCompleta_Valor_Retirada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobCompleta_Valor_Retirada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobGerada_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobGerada_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobGerada_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobGerada_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobGerada_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobGerada_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobGerada_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobGerada_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobGerada_Valor_Retirada) AsCobGeradaValorRetirada0() (CobGeradaValorRetirada0, error) {
	var body CobGeradaValorRetirada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobGerada_Valor_Retirada) FromCobGeradaValorRetirada0(v CobGeradaValorRetirada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobGerada_Valor_Retirada) MergeCobGeradaValorRetirada0(v CobGeradaValorRetirada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobGerada_Valor_Retirada) AsCobGeradaValorRetirada1() (CobGeradaValorRetirada1, error) {
	var body CobGeradaValorRetirada1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobGerada_Valor_Retirada) FromCobGeradaValorRetirada1(v CobGeradaValorRetirada1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobGerada_Valor_Retirada) MergeCobGeradaValorRetirada1(v CobGeradaValorRetirada1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobGerada_Valor_Retirada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobGerada_Valor_Retirada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobPayload_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobPayload_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobPayload_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobPayload_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobPayload_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobPayload_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobPayload_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobPayload_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobPayloadValor_Retirada) AsCobPayloadValorRetirada0() (CobPayloadValorRetirada0, error) {
	var body CobPayloadValorRetirada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobPayloadValor_Retirada) FromCobPayloadValorRetirada0(v CobPayloadValorRetirada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobPayloadValor_Retirada) MergeCobPayloadValorRetirada0(v CobPayloadValorRetirada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobPayloadValor_Retirada) AsCobPayloadValorRetirada1() (CobPayloadValorRetirada1, error) {
	var body CobPayloadValorRetirada1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobPayloadValor_Retirada) FromCobPayloadValorRetirada1(v CobPayloadValorRetirada1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobPayloadValor_Retirada) MergeCobPayloadValorRetirada1(v CobPayloadValorRetirada1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobPayloadValor_Retirada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobPayloadValor_Retirada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobRAtualizacao_Encerramento) AsCobRAtualizacaoEncerramento0() (CobRAtualizacaoEncerramento0, error) {
	var body CobRAtualizacaoEncerramento0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRAtualizacao_Encerramento) FromCobRAtualizacaoEncerramento0(v CobRAtualizacaoEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRAtualizacao_Encerramento) MergeCobRAtualizacaoEncerramento0(v CobRAtualizacaoEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRAtualizacao_Encerramento) AsCobRAtualizacaoEncerramento1() (CobRAtualizacaoEncerramento1, error) {
	var body CobRAtualizacaoEncerramento1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRAtualizacao_Encerramento) FromCobRAtualizacaoEncerramento1(v CobRAtualizacaoEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRAtualizacao_Encerramento) MergeCobRAtualizacaoEncerramento1(v CobRAtualizacaoEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRAtualizacao_Encerramento) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobRAtualizacao_Encerramento) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobRCompleta_Encerramento) AsCobRCompletaEncerramento0() (CobRCompletaEncerramento0, error) {
	var body CobRCompletaEncerramento0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRCompleta_Encerramento) FromCobRCompletaEncerramento0(v CobRCompletaEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRCompleta_Encerramento) MergeCobRCompletaEncerramento0(v CobRCompletaEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRCompleta_Encerramento) AsCobRCompletaEncerramento1() (CobRCompletaEncerramento1, error) {
	var body CobRCompletaEncerramento1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRCompleta_Encerramento) FromCobRCompletaEncerramento1(v CobRCompletaEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRCompleta_Encerramento) MergeCobRCompletaEncerramento1(v CobRCompletaEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRCompleta_Encerramento) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobRCompleta_Encerramento) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobRCompleta_Pix_ComponentesValor) AsPixValorOriginal() (PixValorOriginal, error) {
	var body PixValorOriginal
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRCompleta_Pix_ComponentesValor) FromPixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRCompleta_Pix_ComponentesValor) MergePixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRCompleta_Pix_ComponentesValor) AsPixValorJuros() (PixValorJuros, error) {
	var body PixValorJuros
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRCompleta_Pix_ComponentesValor) FromPixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRCompleta_Pix_ComponentesValor) MergePixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRCompleta_Pix_ComponentesValor) AsPixValorMulta() (PixValorMulta, error) {
	var body PixValorMulta
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRCompleta_Pix_ComponentesValor) FromPixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRCompleta_Pix_ComponentesValor) MergePixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRCompleta_Pix_ComponentesValor) AsPixValorAbatimento() (PixValorAbatimento, error) {
	var body PixValorAbatimento
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRCompleta_Pix_ComponentesValor) FromPixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRCompleta_Pix_ComponentesValor) MergePixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRCompleta_Pix_ComponentesValor) AsPixValorDesconto() (PixValorDesconto, error) {
	var body PixValorDesconto
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRCompleta_Pix_ComponentesValor) FromPixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRCompleta_Pix_ComponentesValor) MergePixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRCompleta_Pix_ComponentesValor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobRCompleta_Pix_ComponentesValor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobRNotification_Encerramento) AsCobRNotificationEncerramento0() (CobRNotificationEncerramento0, error) {
	var body CobRNotificationEncerramento0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRNotification_Encerramento) FromCobRNotificationEncerramento0(v CobRNotificationEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRNotification_Encerramento) MergeCobRNotificationEncerramento0(v CobRNotificationEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRNotification_Encerramento) AsCobRNotificationEncerramento1() (CobRNotificationEncerramento1, error) {
	var body CobRNotificationEncerramento1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRNotification_Encerramento) FromCobRNotificationEncerramento1(v CobRNotificationEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRNotification_Encerramento) MergeCobRNotificationEncerramento1(v CobRNotificationEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRNotification_Encerramento) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobRNotification_Encerramento) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobRNotification_Pix_ComponentesValor) AsPixValorOriginal() (PixValorOriginal, error) {
	var body PixValorOriginal
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRNotification_Pix_ComponentesValor) FromPixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRNotification_Pix_ComponentesValor) MergePixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRNotification_Pix_ComponentesValor) AsPixValorJuros() (PixValorJuros, error) {
	var body PixValorJuros
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRNotification_Pix_ComponentesValor) FromPixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRNotification_Pix_ComponentesValor) MergePixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRNotification_Pix_ComponentesValor) AsPixValorMulta() (PixValorMulta, error) {
	var body PixValorMulta
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRNotification_Pix_ComponentesValor) FromPixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRNotification_Pix_ComponentesValor) MergePixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRNotification_Pix_ComponentesValor) AsPixValorAbatimento() (PixValorAbatimento, error) {
	var body PixValorAbatimento
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRNotification_Pix_ComponentesValor) FromPixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRNotification_Pix_ComponentesValor) MergePixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRNotification_Pix_ComponentesValor) AsPixValorDesconto() (PixValorDesconto, error) {
	var body PixValorDesconto
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRNotification_Pix_ComponentesValor) FromPixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRNotification_Pix_ComponentesValor) MergePixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRNotification_Pix_ComponentesValor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobRNotification_Pix_ComponentesValor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobRevisada_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRevisada_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRevisada_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRevisada_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobRevisada_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobRevisada_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobRevisada_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobRevisada_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobSolicitada_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobSolicitada_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobSolicitada_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobSolicitada_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobSolicitada_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobSolicitada_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobSolicitada_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobSolicitada_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobSolicitada_Valor_Retirada) AsCobSolicitadaValorRetirada0() (CobSolicitadaValorRetirada0, error) {
	var body CobSolicitadaValorRetirada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobSolicitada_Valor_Retirada) FromCobSolicitadaValorRetirada0(v CobSolicitadaValorRetirada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobSolicitada_Valor_Retirada) MergeCobSolicitadaValorRetirada0(v CobSolicitadaValorRetirada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobSolicitada_Valor_Retirada) AsCobSolicitadaValorRetirada1() (CobSolicitadaValorRetirada1, error) {
	var body CobSolicitadaValorRetirada1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobSolicitada_Valor_Retirada) FromCobSolicitadaValorRetirada1(v CobSolicitadaValorRetirada1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobSolicitada_Valor_Retirada) MergeCobSolicitadaValorRetirada1(v CobSolicitadaValorRetirada1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobSolicitada_Valor_Retirada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobSolicitada_Valor_Retirada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobVCompleta_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVCompleta_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVCompleta_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVCompleta_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVCompleta_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVCompleta_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVCompleta_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Cep != nil {
		object["cep"], err = runtime.JSONMarshal(t.Cep)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cep': %w", err)
		}
	}
	if t.Cidade != nil {
		object["cidade"], err = runtime.JSONMarshal(t.Cidade)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
		}
	}
	if t.Email != nil {
		object["email"], err = runtime.JSONMarshal(t.Email)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'email': %w", err)
		}
	}
	if t.Logradouro != nil {
		object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
		}
	}
	if t.Uf != nil {
		object["uf"], err = runtime.JSONMarshal(t.Uf)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'uf': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobVCompleta_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["email"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Email)
		if err != nil {
			return fmt.Errorf("error reading 'email': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t CobVCompleta_Pix_ComponentesValor) AsPixValorOriginal() (PixValorOriginal, error) {
	var body PixValorOriginal
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVCompleta_Pix_ComponentesValor) FromPixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVCompleta_Pix_ComponentesValor) MergePixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVCompleta_Pix_ComponentesValor) AsPixValorSaque() (PixValorSaque, error) {
	var body PixValorSaque
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVCompleta_Pix_ComponentesValor) FromPixValorSaque(v PixValorSaque) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVCompleta_Pix_ComponentesValor) MergePixValorSaque(v PixValorSaque) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVCompleta_Pix_ComponentesValor) AsPixValorTroco() (PixValorTroco, error) {
	var body PixValorTroco
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVCompleta_Pix_ComponentesValor) FromPixValorTroco(v PixValorTroco) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVCompleta_Pix_ComponentesValor) MergePixValorTroco(v PixValorTroco) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVCompleta_Pix_ComponentesValor) AsPixValorJuros() (PixValorJuros, error) {
	var body PixValorJuros
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVCompleta_Pix_ComponentesValor) FromPixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVCompleta_Pix_ComponentesValor) MergePixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVCompleta_Pix_ComponentesValor) AsPixValorMulta() (PixValorMulta, error) {
	var body PixValorMulta
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVCompleta_Pix_ComponentesValor) FromPixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVCompleta_Pix_ComponentesValor) MergePixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVCompleta_Pix_ComponentesValor) AsPixValorAbatimento() (PixValorAbatimento, error) {
	var body PixValorAbatimento
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVCompleta_Pix_ComponentesValor) FromPixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVCompleta_Pix_ComponentesValor) MergePixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVCompleta_Pix_ComponentesValor) AsPixValorDesconto() (PixValorDesconto, error) {
	var body PixValorDesconto
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVCompleta_Pix_ComponentesValor) FromPixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVCompleta_Pix_ComponentesValor) MergePixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVCompleta_Pix_ComponentesValor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobVCompleta_Pix_ComponentesValor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t *CobVCompleta_Recebedor) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["cep"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["cep"], &old) == nil && reflect.DeepEqual(old, t.Cep)
		current := reflect.ValueOf(t.Cep)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Cep = next
		}
	}
	if raw, found := object["cidade"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["cidade"], &old) == nil && reflect.DeepEqual(old, t.Cidade)
		current := reflect.ValueOf(t.Cidade)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Cidade = next
		}
	}
	if raw, found := object["logradouro"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["logradouro"], &old) == nil && reflect.DeepEqual(old, t.Logradouro)
		current := reflect.ValueOf(t.Logradouro)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Logradouro = next
		}
	}
	if raw, found := object["uf"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["uf"], &old) == nil && reflect.DeepEqual(old, t.Uf)
		current := reflect.ValueOf(t.Uf)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Uf = next
		}
	}
}
func (t CobVCompleta_Recebedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVCompleta_Recebedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVCompleta_Recebedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVCompleta_Recebedor) AsCobVCompletaRecebedor1() (CobVCompletaRecebedor1, error) {
	var body CobVCompletaRecebedor1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVCompleta_Recebedor) FromCobVCompletaRecebedor1(v CobVCompletaRecebedor1) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVCompleta_Recebedor) MergeCobVCompletaRecebedor1(v CobVCompletaRecebedor1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVCompleta_Recebedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	object["cep"], err = runtime.JSONMarshal(t.Cep)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'cep': %w", err)
	}
	object["cidade"], err = runtime.JSONMarshal(t.Cidade)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
	}
	object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
	}
	object["uf"], err = runtime.JSONMarshal(t.Uf)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'uf': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobVCompleta_Recebedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t *CobVCompleta_Valor_Desconto) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["modalidade"]; found {
		var old, next int32
		unchanged := runtime.JSONUnmarshal(held["modalidade"], &old) == nil && reflect.DeepEqual(old, t.Modalidade)
		current := reflect.ValueOf(t.Modalidade)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Modalidade = next
		}
	}
}
func (t CobVCompleta_Valor_Desconto) AsCobVCompletaValorDesconto0() (CobVCompletaValorDesconto0, error) {
	var body CobVCompletaValorDesconto0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVCompleta_Valor_Desconto) FromCobVCompletaValorDesconto0(v CobVCompletaValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVCompleta_Valor_Desconto) MergeCobVCompletaValorDesconto0(v CobVCompletaValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVCompleta_Valor_Desconto) AsCobVCompletaValorDesconto1() (CobVCompletaValorDesconto1, error) {
	var body CobVCompletaValorDesconto1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVCompleta_Valor_Desconto) FromCobVCompletaValorDesconto1(v CobVCompletaValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVCompleta_Valor_Desconto) MergeCobVCompletaValorDesconto1(v CobVCompletaValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVCompleta_Valor_Desconto) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	object["modalidade"], err = runtime.JSONMarshal(t.Modalidade)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'modalidade': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobVCompleta_Valor_Desconto) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["modalidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Modalidade)
		if err != nil {
			return fmt.Errorf("error reading 'modalidade': %w", err)
		}
	}
	return err
}
func (t CobVGerada_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVGerada_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVGerada_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVGerada_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVGerada_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVGerada_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVGerada_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Cep != nil {
		object["cep"], err = runtime.JSONMarshal(t.Cep)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cep': %w", err)
		}
	}
	if t.Cidade != nil {
		object["cidade"], err = runtime.JSONMarshal(t.Cidade)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
		}
	}
	if t.Email != nil {
		object["email"], err = runtime.JSONMarshal(t.Email)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'email': %w", err)
		}
	}
	if t.Logradouro != nil {
		object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
		}
	}
	if t.Uf != nil {
		object["uf"], err = runtime.JSONMarshal(t.Uf)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'uf': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobVGerada_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["email"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Email)
		if err != nil {
			return fmt.Errorf("error reading 'email': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t *CobVGerada_Recebedor) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["cep"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["cep"], &old) == nil && reflect.DeepEqual(old, t.Cep)
		current := reflect.ValueOf(t.Cep)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Cep = next
		}
	}
	if raw, found := object["cidade"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["cidade"], &old) == nil && reflect.DeepEqual(old, t.Cidade)
		current := reflect.ValueOf(t.Cidade)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Cidade = next
		}
	}
	if raw, found := object["logradouro"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["logradouro"], &old) == nil && reflect.DeepEqual(old, t.Logradouro)
		current := reflect.ValueOf(t.Logradouro)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Logradouro = next
		}
	}
	if raw, found := object["uf"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["uf"], &old) == nil && reflect.DeepEqual(old, t.Uf)
		current := reflect.ValueOf(t.Uf)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Uf = next
		}
	}
}
func (t CobVGerada_Recebedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVGerada_Recebedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVGerada_Recebedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVGerada_Recebedor) AsCobVGeradaRecebedor1() (CobVGeradaRecebedor1, error) {
	var body CobVGeradaRecebedor1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVGerada_Recebedor) FromCobVGeradaRecebedor1(v CobVGeradaRecebedor1) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVGerada_Recebedor) MergeCobVGeradaRecebedor1(v CobVGeradaRecebedor1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVGerada_Recebedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	object["cep"], err = runtime.JSONMarshal(t.Cep)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'cep': %w", err)
	}
	object["cidade"], err = runtime.JSONMarshal(t.Cidade)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
	}
	object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
	}
	object["uf"], err = runtime.JSONMarshal(t.Uf)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'uf': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobVGerada_Recebedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t *CobVGerada_Valor_Desconto) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["modalidade"]; found {
		var old, next int32
		unchanged := runtime.JSONUnmarshal(held["modalidade"], &old) == nil && reflect.DeepEqual(old, t.Modalidade)
		current := reflect.ValueOf(t.Modalidade)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Modalidade = next
		}
	}
}
func (t CobVGerada_Valor_Desconto) AsCobVGeradaValorDesconto0() (CobVGeradaValorDesconto0, error) {
	var body CobVGeradaValorDesconto0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVGerada_Valor_Desconto) FromCobVGeradaValorDesconto0(v CobVGeradaValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVGerada_Valor_Desconto) MergeCobVGeradaValorDesconto0(v CobVGeradaValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVGerada_Valor_Desconto) AsCobVGeradaValorDesconto1() (CobVGeradaValorDesconto1, error) {
	var body CobVGeradaValorDesconto1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVGerada_Valor_Desconto) FromCobVGeradaValorDesconto1(v CobVGeradaValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVGerada_Valor_Desconto) MergeCobVGeradaValorDesconto1(v CobVGeradaValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVGerada_Valor_Desconto) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	object["modalidade"], err = runtime.JSONMarshal(t.Modalidade)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'modalidade': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobVGerada_Valor_Desconto) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["modalidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Modalidade)
		if err != nil {
			return fmt.Errorf("error reading 'modalidade': %w", err)
		}
	}
	return err
}
func (t CobVPayload_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVPayload_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVPayload_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVPayload_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVPayload_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVPayload_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVPayload_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobVPayload_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t *CobVPayload_Recebedor) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["cep"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["cep"], &old) == nil && reflect.DeepEqual(old, t.Cep)
		current := reflect.ValueOf(t.Cep)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Cep = next
		}
	}
	if raw, found := object["cidade"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["cidade"], &old) == nil && reflect.DeepEqual(old, t.Cidade)
		current := reflect.ValueOf(t.Cidade)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Cidade = next
		}
	}
	if raw, found := object["logradouro"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["logradouro"], &old) == nil && reflect.DeepEqual(old, t.Logradouro)
		current := reflect.ValueOf(t.Logradouro)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Logradouro = next
		}
	}
	if raw, found := object["uf"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["uf"], &old) == nil && reflect.DeepEqual(old, t.Uf)
		current := reflect.ValueOf(t.Uf)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Uf = next
		}
	}
}
func (t CobVPayload_Recebedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVPayload_Recebedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVPayload_Recebedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVPayload_Recebedor) AsCobVPayloadRecebedor1() (CobVPayloadRecebedor1, error) {
	var body CobVPayloadRecebedor1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVPayload_Recebedor) FromCobVPayloadRecebedor1(v CobVPayloadRecebedor1) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVPayload_Recebedor) MergeCobVPayloadRecebedor1(v CobVPayloadRecebedor1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVPayload_Recebedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	object["cep"], err = runtime.JSONMarshal(t.Cep)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'cep': %w", err)
	}
	object["cidade"], err = runtime.JSONMarshal(t.Cidade)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
	}
	object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
	}
	object["uf"], err = runtime.JSONMarshal(t.Uf)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'uf': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobVPayload_Recebedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t CobVRevisada_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVRevisada_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVRevisada_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVRevisada_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVRevisada_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVRevisada_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVRevisada_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Cep != nil {
		object["cep"], err = runtime.JSONMarshal(t.Cep)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cep': %w", err)
		}
	}
	if t.Cidade != nil {
		object["cidade"], err = runtime.JSONMarshal(t.Cidade)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
		}
	}
	if t.Email != nil {
		object["email"], err = runtime.JSONMarshal(t.Email)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'email': %w", err)
		}
	}
	if t.Logradouro != nil {
		object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
		}
	}
	if t.Uf != nil {
		object["uf"], err = runtime.JSONMarshal(t.Uf)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'uf': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobVRevisada_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["email"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Email)
		if err != nil {
			return fmt.Errorf("error reading 'email': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t CobVSolicitada_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVSolicitada_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVSolicitada_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVSolicitada_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVSolicitada_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobVSolicitada_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobVSolicitada_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Cep != nil {
		object["cep"], err = runtime.JSONMarshal(t.Cep)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cep': %w", err)
		}
	}
	if t.Cidade != nil {
		object["cidade"], err = runtime.JSONMarshal(t.Cidade)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
		}
	}
	if t.Email != nil {
		object["email"], err = runtime.JSONMarshal(t.Email)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'email': %w", err)
		}
	}
	if t.Logradouro != nil {
		object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
		}
	}
	if t.Uf != nil {
		object["uf"], err = runtime.JSONMarshal(t.Uf)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'uf': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobVSolicitada_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["email"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Email)
		if err != nil {
			return fmt.Errorf("error reading 'email': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t *CobVSolicitada_Valor_Desconto) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["modalidade"]; found {
		var old, next int32
		unchanged := runtime.JSONUnmarshal(held["modalidade"], &old) == nil && reflect.DeepEqual(old, t.Modalidade)
		current := reflect.ValueOf(t.Modalidade)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Modalidade = next
		}
	}
}
func (t CobVSolicitada_Valor_Desconto) AsCobVSolicitadaValorDesconto0() (CobVSolicitadaValorDesconto0, error) {
	var body CobVSolicitadaValorDesconto0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVSolicitada_Valor_Desconto) FromCobVSolicitadaValorDesconto0(v CobVSolicitadaValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVSolicitada_Valor_Desconto) MergeCobVSolicitadaValorDesconto0(v CobVSolicitadaValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVSolicitada_Valor_Desconto) AsCobVSolicitadaValorDesconto1() (CobVSolicitadaValorDesconto1, error) {
	var body CobVSolicitadaValorDesconto1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVSolicitada_Valor_Desconto) FromCobVSolicitadaValorDesconto1(v CobVSolicitadaValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVSolicitada_Valor_Desconto) MergeCobVSolicitadaValorDesconto1(v CobVSolicitadaValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVSolicitada_Valor_Desconto) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	object["modalidade"], err = runtime.JSONMarshal(t.Modalidade)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'modalidade': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobVSolicitada_Valor_Desconto) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["modalidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Modalidade)
		if err != nil {
			return fmt.Errorf("error reading 'modalidade': %w", err)
		}
	}
	return err
}
func (t *CobVValor_Desconto) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["modalidade"]; found {
		var old, next int32
		unchanged := runtime.JSONUnmarshal(held["modalidade"], &old) == nil && reflect.DeepEqual(old, t.Modalidade)
		current := reflect.ValueOf(t.Modalidade)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Modalidade = next
		}
	}
}
func (t CobVValor_Desconto) AsCobVValorDesconto0() (CobVValorDesconto0, error) {
	var body CobVValorDesconto0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVValor_Desconto) FromCobVValorDesconto0(v CobVValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVValor_Desconto) MergeCobVValorDesconto0(v CobVValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVValor_Desconto) AsCobVValorDesconto1() (CobVValorDesconto1, error) {
	var body CobVValorDesconto1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobVValor_Desconto) FromCobVValorDesconto1(v CobVValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobVValor_Desconto) MergeCobVValorDesconto1(v CobVValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobVValor_Desconto) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	object["modalidade"], err = runtime.JSONMarshal(t.Modalidade)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'modalidade': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobVValor_Desconto) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["modalidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Modalidade)
		if err != nil {
			return fmt.Errorf("error reading 'modalidade': %w", err)
		}
	}
	return err
}
func (t CobValor_Retirada) AsCobValorRetirada0() (CobValorRetirada0, error) {
	var body CobValorRetirada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobValor_Retirada) FromCobValorRetirada0(v CobValorRetirada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobValor_Retirada) MergeCobValorRetirada0(v CobValorRetirada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobValor_Retirada) AsCobValorRetirada1() (CobValorRetirada1, error) {
	var body CobValorRetirada1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobValor_Retirada) FromCobValorRetirada1(v CobValorRetirada1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobValor_Retirada) MergeCobValorRetirada1(v CobValorRetirada1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobValor_Retirada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobValor_Retirada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobsConsultadas_Cobs_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsConsultadas_Cobs_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsConsultadas_Cobs_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsConsultadas_Cobs_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsConsultadas_Cobs_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsConsultadas_Cobs_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsConsultadas_Cobs_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobsConsultadas_Cobs_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobsConsultadas_Cobs_Pix_ComponentesValor) AsPixValorOriginal() (PixValorOriginal, error) {
	var body PixValorOriginal
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) FromPixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) MergePixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsConsultadas_Cobs_Pix_ComponentesValor) AsPixValorSaque() (PixValorSaque, error) {
	var body PixValorSaque
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) FromPixValorSaque(v PixValorSaque) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) MergePixValorSaque(v PixValorSaque) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsConsultadas_Cobs_Pix_ComponentesValor) AsPixValorTroco() (PixValorTroco, error) {
	var body PixValorTroco
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) FromPixValorTroco(v PixValorTroco) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) MergePixValorTroco(v PixValorTroco) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsConsultadas_Cobs_Pix_ComponentesValor) AsPixValorJuros() (PixValorJuros, error) {
	var body PixValorJuros
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) FromPixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) MergePixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsConsultadas_Cobs_Pix_ComponentesValor) AsPixValorMulta() (PixValorMulta, error) {
	var body PixValorMulta
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) FromPixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) MergePixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsConsultadas_Cobs_Pix_ComponentesValor) AsPixValorAbatimento() (PixValorAbatimento, error) {
	var body PixValorAbatimento
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) FromPixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) MergePixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsConsultadas_Cobs_Pix_ComponentesValor) AsPixValorDesconto() (PixValorDesconto, error) {
	var body PixValorDesconto
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) FromPixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) MergePixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsConsultadas_Cobs_Pix_ComponentesValor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobsConsultadas_Cobs_Pix_ComponentesValor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobsConsultadas_Cobs_Valor_Retirada) AsCobsConsultadasCobsValorRetirada0() (CobsConsultadasCobsValorRetirada0, error) {
	var body CobsConsultadasCobsValorRetirada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsConsultadas_Cobs_Valor_Retirada) FromCobsConsultadasCobsValorRetirada0(v CobsConsultadasCobsValorRetirada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsConsultadas_Cobs_Valor_Retirada) MergeCobsConsultadasCobsValorRetirada0(v CobsConsultadasCobsValorRetirada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsConsultadas_Cobs_Valor_Retirada) AsCobsConsultadasCobsValorRetirada1() (CobsConsultadasCobsValorRetirada1, error) {
	var body CobsConsultadasCobsValorRetirada1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsConsultadas_Cobs_Valor_Retirada) FromCobsConsultadasCobsValorRetirada1(v CobsConsultadasCobsValorRetirada1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsConsultadas_Cobs_Valor_Retirada) MergeCobsConsultadasCobsValorRetirada1(v CobsConsultadasCobsValorRetirada1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsConsultadas_Cobs_Valor_Retirada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobsConsultadas_Cobs_Valor_Retirada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t CobsVConsultadas_Cobs_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsVConsultadas_Cobs_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsVConsultadas_Cobs_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsVConsultadas_Cobs_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsVConsultadas_Cobs_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsVConsultadas_Cobs_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsVConsultadas_Cobs_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Cep != nil {
		object["cep"], err = runtime.JSONMarshal(t.Cep)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cep': %w", err)
		}
	}
	if t.Cidade != nil {
		object["cidade"], err = runtime.JSONMarshal(t.Cidade)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
		}
	}
	if t.Email != nil {
		object["email"], err = runtime.JSONMarshal(t.Email)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'email': %w", err)
		}
	}
	if t.Logradouro != nil {
		object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
		}
	}
	if t.Uf != nil {
		object["uf"], err = runtime.JSONMarshal(t.Uf)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'uf': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobsVConsultadas_Cobs_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["email"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Email)
		if err != nil {
			return fmt.Errorf("error reading 'email': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t CobsVConsultadas_Cobs_Pix_ComponentesValor) AsPixValorOriginal() (PixValorOriginal, error) {
	var body PixValorOriginal
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) FromPixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) MergePixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsVConsultadas_Cobs_Pix_ComponentesValor) AsPixValorSaque() (PixValorSaque, error) {
	var body PixValorSaque
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) FromPixValorSaque(v PixValorSaque) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) MergePixValorSaque(v PixValorSaque) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsVConsultadas_Cobs_Pix_ComponentesValor) AsPixValorTroco() (PixValorTroco, error) {
	var body PixValorTroco
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) FromPixValorTroco(v PixValorTroco) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) MergePixValorTroco(v PixValorTroco) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsVConsultadas_Cobs_Pix_ComponentesValor) AsPixValorJuros() (PixValorJuros, error) {
	var body PixValorJuros
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) FromPixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) MergePixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsVConsultadas_Cobs_Pix_ComponentesValor) AsPixValorMulta() (PixValorMulta, error) {
	var body PixValorMulta
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) FromPixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) MergePixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsVConsultadas_Cobs_Pix_ComponentesValor) AsPixValorAbatimento() (PixValorAbatimento, error) {
	var body PixValorAbatimento
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) FromPixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) MergePixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsVConsultadas_Cobs_Pix_ComponentesValor) AsPixValorDesconto() (PixValorDesconto, error) {
	var body PixValorDesconto
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) FromPixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) MergePixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t CobsVConsultadas_Cobs_Pix_ComponentesValor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *CobsVConsultadas_Cobs_Pix_ComponentesValor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t *CobsVConsultadas_Cobs_Recebedor) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["cep"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["cep"], &old) == nil && reflect.DeepEqual(old, t.Cep)
		current := reflect.ValueOf(t.Cep)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Cep = next
		}
	}
	if raw, found := object["cidade"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["cidade"], &old) == nil && reflect.DeepEqual(old, t.Cidade)
		current := reflect.ValueOf(t.Cidade)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Cidade = next
		}
	}
	if raw, found := object["logradouro"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["logradouro"], &old) == nil && reflect.DeepEqual(old, t.Logradouro)
		current := reflect.ValueOf(t.Logradouro)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Logradouro = next
		}
	}
	if raw, found := object["uf"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["uf"], &old) == nil && reflect.DeepEqual(old, t.Uf)
		current := reflect.ValueOf(t.Uf)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Uf = next
		}
	}
}
func (t CobsVConsultadas_Cobs_Recebedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsVConsultadas_Cobs_Recebedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobsVConsultadas_Cobs_Recebedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobsVConsultadas_Cobs_Recebedor) AsCobsVConsultadasCobsRecebedor1() (CobsVConsultadasCobsRecebedor1, error) {
	var body CobsVConsultadasCobsRecebedor1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsVConsultadas_Cobs_Recebedor) FromCobsVConsultadasCobsRecebedor1(v CobsVConsultadasCobsRecebedor1) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobsVConsultadas_Cobs_Recebedor) MergeCobsVConsultadasCobsRecebedor1(v CobsVConsultadasCobsRecebedor1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobsVConsultadas_Cobs_Recebedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	object["cep"], err = runtime.JSONMarshal(t.Cep)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'cep': %w", err)
	}
	object["cidade"], err = runtime.JSONMarshal(t.Cidade)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
	}
	object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
	}
	object["uf"], err = runtime.JSONMarshal(t.Uf)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'uf': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobsVConsultadas_Cobs_Recebedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t *CobsVConsultadas_Cobs_Valor_Desconto) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["modalidade"]; found {
		var old, next int32
		unchanged := runtime.JSONUnmarshal(held["modalidade"], &old) == nil && reflect.DeepEqual(old, t.Modalidade)
		current := reflect.ValueOf(t.Modalidade)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Modalidade = next
		}
	}
}
func (t CobsVConsultadas_Cobs_Valor_Desconto) AsCobsVConsultadasCobsValorDesconto0() (CobsVConsultadasCobsValorDesconto0, error) {
	var body CobsVConsultadasCobsValorDesconto0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsVConsultadas_Cobs_Valor_Desconto) FromCobsVConsultadasCobsValorDesconto0(v CobsVConsultadasCobsValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobsVConsultadas_Cobs_Valor_Desconto) MergeCobsVConsultadasCobsValorDesconto0(v CobsVConsultadasCobsValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobsVConsultadas_Cobs_Valor_Desconto) AsCobsVConsultadasCobsValorDesconto1() (CobsVConsultadasCobsValorDesconto1, error) {
	var body CobsVConsultadasCobsValorDesconto1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *CobsVConsultadas_Cobs_Valor_Desconto) FromCobsVConsultadasCobsValorDesconto1(v CobsVConsultadasCobsValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *CobsVConsultadas_Cobs_Valor_Desconto) MergeCobsVConsultadasCobsValorDesconto1(v CobsVConsultadasCobsValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t CobsVConsultadas_Cobs_Valor_Desconto) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	object["modalidade"], err = runtime.JSONMarshal(t.Modalidade)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'modalidade': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *CobsVConsultadas_Cobs_Valor_Desconto) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["modalidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Modalidade)
		if err != nil {
			return fmt.Errorf("error reading 'modalidade': %w", err)
		}
	}
	return err
}
func (t DadosDevedor_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *DadosDevedor_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *DadosDevedor_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t DadosDevedor_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *DadosDevedor_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *DadosDevedor_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t DadosDevedor_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Cep != nil {
		object["cep"], err = runtime.JSONMarshal(t.Cep)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cep': %w", err)
		}
	}
	if t.Cidade != nil {
		object["cidade"], err = runtime.JSONMarshal(t.Cidade)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
		}
	}
	if t.Email != nil {
		object["email"], err = runtime.JSONMarshal(t.Email)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'email': %w", err)
		}
	}
	if t.Logradouro != nil {
		object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
		}
	}
	if t.Uf != nil {
		object["uf"], err = runtime.JSONMarshal(t.Uf)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'uf': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *DadosDevedor_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["email"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Email)
		if err != nil {
			return fmt.Errorf("error reading 'email': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t DadosPagadorRec_Pagador) AsCPF() (CPF, error) {
	var body CPF
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *DadosPagadorRec_Pagador) FromCPF(v CPF) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *DadosPagadorRec_Pagador) MergeCPF(v CPF) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t DadosPagadorRec_Pagador) AsCNPJ() (CNPJ, error) {
	var body CNPJ
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *DadosPagadorRec_Pagador) FromCNPJ(v CNPJ) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *DadosPagadorRec_Pagador) MergeCNPJ(v CNPJ) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t DadosPagadorRec_Pagador) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.CodMun != nil {
		object["codMun"], err = runtime.JSONMarshal(t.CodMun)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'codMun': %w", err)
		}
	}
	if t.IspbParticipante != nil {
		object["ispbParticipante"], err = runtime.JSONMarshal(t.IspbParticipante)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'ispbParticipante': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *DadosPagadorRec_Pagador) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["codMun"]; found {
		err = runtime.JSONUnmarshal(raw, &t.CodMun)
		if err != nil {
			return fmt.Errorf("error reading 'codMun': %w", err)
		}
	}
	if raw, found := object["ispbParticipante"]; found {
		err = runtime.JSONUnmarshal(raw, &t.IspbParticipante)
		if err != nil {
			return fmt.Errorf("error reading 'ispbParticipante': %w", err)
		}
	}
	return err
}
func (t *DadosRecebedor_Recebedor) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["cep"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["cep"], &old) == nil && reflect.DeepEqual(old, t.Cep)
		current := reflect.ValueOf(t.Cep)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Cep = next
		}
	}
	if raw, found := object["cidade"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["cidade"], &old) == nil && reflect.DeepEqual(old, t.Cidade)
		current := reflect.ValueOf(t.Cidade)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Cidade = next
		}
	}
	if raw, found := object["logradouro"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["logradouro"], &old) == nil && reflect.DeepEqual(old, t.Logradouro)
		current := reflect.ValueOf(t.Logradouro)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Logradouro = next
		}
	}
	if raw, found := object["uf"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["uf"], &old) == nil && reflect.DeepEqual(old, t.Uf)
		current := reflect.ValueOf(t.Uf)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Uf = next
		}
	}
}
func (t DadosRecebedor_Recebedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *DadosRecebedor_Recebedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *DadosRecebedor_Recebedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t DadosRecebedor_Recebedor) AsDadosRecebedorRecebedor1() (DadosRecebedorRecebedor1, error) {
	var body DadosRecebedorRecebedor1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *DadosRecebedor_Recebedor) FromDadosRecebedorRecebedor1(v DadosRecebedorRecebedor1) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *DadosRecebedor_Recebedor) MergeDadosRecebedorRecebedor1(v DadosRecebedorRecebedor1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t DadosRecebedor_Recebedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	object["cep"], err = runtime.JSONMarshal(t.Cep)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'cep': %w", err)
	}
	object["cidade"], err = runtime.JSONMarshal(t.Cidade)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
	}
	object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
	}
	object["uf"], err = runtime.JSONMarshal(t.Uf)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'uf': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *DadosRecebedor_Recebedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t Pix_ComponentesValor) AsPixValorOriginal() (PixValorOriginal, error) {
	var body PixValorOriginal
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *Pix_ComponentesValor) FromPixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *Pix_ComponentesValor) MergePixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t Pix_ComponentesValor) AsPixValorSaque() (PixValorSaque, error) {
	var body PixValorSaque
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *Pix_ComponentesValor) FromPixValorSaque(v PixValorSaque) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *Pix_ComponentesValor) MergePixValorSaque(v PixValorSaque) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t Pix_ComponentesValor) AsPixValorTroco() (PixValorTroco, error) {
	var body PixValorTroco
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *Pix_ComponentesValor) FromPixValorTroco(v PixValorTroco) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *Pix_ComponentesValor) MergePixValorTroco(v PixValorTroco) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t Pix_ComponentesValor) AsPixValorJuros() (PixValorJuros, error) {
	var body PixValorJuros
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *Pix_ComponentesValor) FromPixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *Pix_ComponentesValor) MergePixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t Pix_ComponentesValor) AsPixValorMulta() (PixValorMulta, error) {
	var body PixValorMulta
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *Pix_ComponentesValor) FromPixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *Pix_ComponentesValor) MergePixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t Pix_ComponentesValor) AsPixValorAbatimento() (PixValorAbatimento, error) {
	var body PixValorAbatimento
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *Pix_ComponentesValor) FromPixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *Pix_ComponentesValor) MergePixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t Pix_ComponentesValor) AsPixValorDesconto() (PixValorDesconto, error) {
	var body PixValorDesconto
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *Pix_ComponentesValor) FromPixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *Pix_ComponentesValor) MergePixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t Pix_ComponentesValor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *Pix_ComponentesValor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t PixAutomatico_ComponentesValor) AsPixValorOriginal() (PixValorOriginal, error) {
	var body PixValorOriginal
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PixAutomatico_ComponentesValor) FromPixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PixAutomatico_ComponentesValor) MergePixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PixAutomatico_ComponentesValor) AsPixValorJuros() (PixValorJuros, error) {
	var body PixValorJuros
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PixAutomatico_ComponentesValor) FromPixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PixAutomatico_ComponentesValor) MergePixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PixAutomatico_ComponentesValor) AsPixValorMulta() (PixValorMulta, error) {
	var body PixValorMulta
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PixAutomatico_ComponentesValor) FromPixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PixAutomatico_ComponentesValor) MergePixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PixAutomatico_ComponentesValor) AsPixValorAbatimento() (PixValorAbatimento, error) {
	var body PixValorAbatimento
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PixAutomatico_ComponentesValor) FromPixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PixAutomatico_ComponentesValor) MergePixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PixAutomatico_ComponentesValor) AsPixValorDesconto() (PixValorDesconto, error) {
	var body PixValorDesconto
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PixAutomatico_ComponentesValor) FromPixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PixAutomatico_ComponentesValor) MergePixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PixAutomatico_ComponentesValor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *PixAutomatico_ComponentesValor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecAtivacao_Ativacao_DadosJornada) AsRecAtivacaoAtivacaoDadosJornada0() (RecAtivacaoAtivacaoDadosJornada0, error) {
	var body RecAtivacaoAtivacaoDadosJornada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecAtivacao_Ativacao_DadosJornada) FromRecAtivacaoAtivacaoDadosJornada0(v RecAtivacaoAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecAtivacao_Ativacao_DadosJornada) MergeRecAtivacaoAtivacaoDadosJornada0(v RecAtivacaoAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecAtivacao_Ativacao_DadosJornada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecAtivacao_Ativacao_DadosJornada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecAtivacaoSolicitada_Ativacao_DadosJornada) AsRecAtivacaoSolicitadaAtivacaoDadosJornada0() (RecAtivacaoSolicitadaAtivacaoDadosJornada0, error) {
	var body RecAtivacaoSolicitadaAtivacaoDadosJornada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecAtivacaoSolicitada_Ativacao_DadosJornada) FromRecAtivacaoSolicitadaAtivacaoDadosJornada0(v RecAtivacaoSolicitadaAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecAtivacaoSolicitada_Ativacao_DadosJornada) MergeRecAtivacaoSolicitadaAtivacaoDadosJornada0(v RecAtivacaoSolicitadaAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecAtivacaoSolicitada_Ativacao_DadosJornada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecAtivacaoSolicitada_Ativacao_DadosJornada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecBase_Vinculo_Devedor) AsPessoaFisicaRecorrencia() (PessoaFisicaRecorrencia, error) {
	var body PessoaFisicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecBase_Vinculo_Devedor) FromPessoaFisicaRecorrencia(v PessoaFisicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecBase_Vinculo_Devedor) MergePessoaFisicaRecorrencia(v PessoaFisicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecBase_Vinculo_Devedor) AsPessoaJuridicaRecorrencia() (PessoaJuridicaRecorrencia, error) {
	var body PessoaJuridicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecBase_Vinculo_Devedor) FromPessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecBase_Vinculo_Devedor) MergePessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecBase_Vinculo_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecBase_Vinculo_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecCompleta_Ativacao_DadosJornada) AsRecCompletaAtivacaoDadosJornada0() (RecCompletaAtivacaoDadosJornada0, error) {
	var body RecCompletaAtivacaoDadosJornada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompleta_Ativacao_DadosJornada) FromRecCompletaAtivacaoDadosJornada0(v RecCompletaAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompleta_Ativacao_DadosJornada) MergeRecCompletaAtivacaoDadosJornada0(v RecCompletaAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompleta_Ativacao_DadosJornada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecCompleta_Ativacao_DadosJornada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecCompleta_Encerramento) AsRecCompletaEncerramento0() (RecCompletaEncerramento0, error) {
	var body RecCompletaEncerramento0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompleta_Encerramento) FromRecCompletaEncerramento0(v RecCompletaEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompleta_Encerramento) MergeRecCompletaEncerramento0(v RecCompletaEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompleta_Encerramento) AsRecCompletaEncerramento1() (RecCompletaEncerramento1, error) {
	var body RecCompletaEncerramento1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompleta_Encerramento) FromRecCompletaEncerramento1(v RecCompletaEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompleta_Encerramento) MergeRecCompletaEncerramento1(v RecCompletaEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompleta_Encerramento) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecCompleta_Encerramento) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecCompleta_Pagador) AsCPF() (CPF, error) {
	var body CPF
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompleta_Pagador) FromCPF(v CPF) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompleta_Pagador) MergeCPF(v CPF) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompleta_Pagador) AsCNPJ() (CNPJ, error) {
	var body CNPJ
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompleta_Pagador) FromCNPJ(v CNPJ) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompleta_Pagador) MergeCNPJ(v CNPJ) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompleta_Pagador) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.CodMun != nil {
		object["codMun"], err = runtime.JSONMarshal(t.CodMun)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'codMun': %w", err)
		}
	}
	if t.IspbParticipante != nil {
		object["ispbParticipante"], err = runtime.JSONMarshal(t.IspbParticipante)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'ispbParticipante': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *RecCompleta_Pagador) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["codMun"]; found {
		err = runtime.JSONUnmarshal(raw, &t.CodMun)
		if err != nil {
			return fmt.Errorf("error reading 'codMun': %w", err)
		}
	}
	if raw, found := object["ispbParticipante"]; found {
		err = runtime.JSONUnmarshal(raw, &t.IspbParticipante)
		if err != nil {
			return fmt.Errorf("error reading 'ispbParticipante': %w", err)
		}
	}
	return err
}
func (t RecCompleta_Recebedor) AsPessoaJuridicaRecorrencia() (PessoaJuridicaRecorrencia, error) {
	var body PessoaJuridicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompleta_Recebedor) FromPessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompleta_Recebedor) MergePessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompleta_Recebedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Convenio != nil {
		object["convenio"], err = runtime.JSONMarshal(t.Convenio)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'convenio': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *RecCompleta_Recebedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["convenio"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Convenio)
		if err != nil {
			return fmt.Errorf("error reading 'convenio': %w", err)
		}
	}
	return err
}
func (t RecCompleta_Vinculo_Devedor) AsPessoaFisicaRecorrencia() (PessoaFisicaRecorrencia, error) {
	var body PessoaFisicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompleta_Vinculo_Devedor) FromPessoaFisicaRecorrencia(v PessoaFisicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompleta_Vinculo_Devedor) MergePessoaFisicaRecorrencia(v PessoaFisicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompleta_Vinculo_Devedor) AsPessoaJuridicaRecorrencia() (PessoaJuridicaRecorrencia, error) {
	var body PessoaJuridicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompleta_Vinculo_Devedor) FromPessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompleta_Vinculo_Devedor) MergePessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompleta_Vinculo_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecCompleta_Vinculo_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecCompletaPesquisada_Ativacao_DadosJornada) AsRecCompletaPesquisadaAtivacaoDadosJornada0() (RecCompletaPesquisadaAtivacaoDadosJornada0, error) {
	var body RecCompletaPesquisadaAtivacaoDadosJornada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompletaPesquisada_Ativacao_DadosJornada) FromRecCompletaPesquisadaAtivacaoDadosJornada0(v RecCompletaPesquisadaAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompletaPesquisada_Ativacao_DadosJornada) MergeRecCompletaPesquisadaAtivacaoDadosJornada0(v RecCompletaPesquisadaAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompletaPesquisada_Ativacao_DadosJornada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecCompletaPesquisada_Ativacao_DadosJornada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecCompletaPesquisada_Encerramento) AsRecCompletaPesquisadaEncerramento0() (RecCompletaPesquisadaEncerramento0, error) {
	var body RecCompletaPesquisadaEncerramento0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompletaPesquisada_Encerramento) FromRecCompletaPesquisadaEncerramento0(v RecCompletaPesquisadaEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompletaPesquisada_Encerramento) MergeRecCompletaPesquisadaEncerramento0(v RecCompletaPesquisadaEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompletaPesquisada_Encerramento) AsRecCompletaPesquisadaEncerramento1() (RecCompletaPesquisadaEncerramento1, error) {
	var body RecCompletaPesquisadaEncerramento1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompletaPesquisada_Encerramento) FromRecCompletaPesquisadaEncerramento1(v RecCompletaPesquisadaEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompletaPesquisada_Encerramento) MergeRecCompletaPesquisadaEncerramento1(v RecCompletaPesquisadaEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompletaPesquisada_Encerramento) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecCompletaPesquisada_Encerramento) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecCompletaPesquisada_Pagador) AsCPF() (CPF, error) {
	var body CPF
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompletaPesquisada_Pagador) FromCPF(v CPF) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompletaPesquisada_Pagador) MergeCPF(v CPF) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompletaPesquisada_Pagador) AsCNPJ() (CNPJ, error) {
	var body CNPJ
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompletaPesquisada_Pagador) FromCNPJ(v CNPJ) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompletaPesquisada_Pagador) MergeCNPJ(v CNPJ) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompletaPesquisada_Pagador) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.CodMun != nil {
		object["codMun"], err = runtime.JSONMarshal(t.CodMun)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'codMun': %w", err)
		}
	}
	if t.IspbParticipante != nil {
		object["ispbParticipante"], err = runtime.JSONMarshal(t.IspbParticipante)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'ispbParticipante': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *RecCompletaPesquisada_Pagador) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["codMun"]; found {
		err = runtime.JSONUnmarshal(raw, &t.CodMun)
		if err != nil {
			return fmt.Errorf("error reading 'codMun': %w", err)
		}
	}
	if raw, found := object["ispbParticipante"]; found {
		err = runtime.JSONUnmarshal(raw, &t.IspbParticipante)
		if err != nil {
			return fmt.Errorf("error reading 'ispbParticipante': %w", err)
		}
	}
	return err
}
func (t RecCompletaPesquisada_Recebedor) AsPessoaJuridicaRecorrencia() (PessoaJuridicaRecorrencia, error) {
	var body PessoaJuridicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompletaPesquisada_Recebedor) FromPessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompletaPesquisada_Recebedor) MergePessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompletaPesquisada_Recebedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Convenio != nil {
		object["convenio"], err = runtime.JSONMarshal(t.Convenio)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'convenio': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *RecCompletaPesquisada_Recebedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["convenio"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Convenio)
		if err != nil {
			return fmt.Errorf("error reading 'convenio': %w", err)
		}
	}
	return err
}
func (t RecCompletaPesquisada_Vinculo_Devedor) AsPessoaFisicaRecorrencia() (PessoaFisicaRecorrencia, error) {
	var body PessoaFisicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompletaPesquisada_Vinculo_Devedor) FromPessoaFisicaRecorrencia(v PessoaFisicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompletaPesquisada_Vinculo_Devedor) MergePessoaFisicaRecorrencia(v PessoaFisicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompletaPesquisada_Vinculo_Devedor) AsPessoaJuridicaRecorrencia() (PessoaJuridicaRecorrencia, error) {
	var body PessoaJuridicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecCompletaPesquisada_Vinculo_Devedor) FromPessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecCompletaPesquisada_Vinculo_Devedor) MergePessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecCompletaPesquisada_Vinculo_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecCompletaPesquisada_Vinculo_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecEncerramento_Encerramento) AsRecEncerramentoEncerramento0() (RecEncerramentoEncerramento0, error) {
	var body RecEncerramentoEncerramento0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecEncerramento_Encerramento) FromRecEncerramentoEncerramento0(v RecEncerramentoEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecEncerramento_Encerramento) MergeRecEncerramentoEncerramento0(v RecEncerramentoEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecEncerramento_Encerramento) AsRecEncerramentoEncerramento1() (RecEncerramentoEncerramento1, error) {
	var body RecEncerramentoEncerramento1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecEncerramento_Encerramento) FromRecEncerramentoEncerramento1(v RecEncerramentoEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecEncerramento_Encerramento) MergeRecEncerramentoEncerramento1(v RecEncerramentoEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecEncerramento_Encerramento) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecEncerramento_Encerramento) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecGerada_Ativacao_DadosJornada) AsRecGeradaAtivacaoDadosJornada0() (RecGeradaAtivacaoDadosJornada0, error) {
	var body RecGeradaAtivacaoDadosJornada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecGerada_Ativacao_DadosJornada) FromRecGeradaAtivacaoDadosJornada0(v RecGeradaAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecGerada_Ativacao_DadosJornada) MergeRecGeradaAtivacaoDadosJornada0(v RecGeradaAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecGerada_Ativacao_DadosJornada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecGerada_Ativacao_DadosJornada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecGerada_Encerramento) AsRecGeradaEncerramento0() (RecGeradaEncerramento0, error) {
	var body RecGeradaEncerramento0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecGerada_Encerramento) FromRecGeradaEncerramento0(v RecGeradaEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecGerada_Encerramento) MergeRecGeradaEncerramento0(v RecGeradaEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecGerada_Encerramento) AsRecGeradaEncerramento1() (RecGeradaEncerramento1, error) {
	var body RecGeradaEncerramento1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecGerada_Encerramento) FromRecGeradaEncerramento1(v RecGeradaEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecGerada_Encerramento) MergeRecGeradaEncerramento1(v RecGeradaEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecGerada_Encerramento) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecGerada_Encerramento) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecGerada_Recebedor) AsPessoaJuridicaRecorrencia() (PessoaJuridicaRecorrencia, error) {
	var body PessoaJuridicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecGerada_Recebedor) FromPessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecGerada_Recebedor) MergePessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecGerada_Recebedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Convenio != nil {
		object["convenio"], err = runtime.JSONMarshal(t.Convenio)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'convenio': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *RecGerada_Recebedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["convenio"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Convenio)
		if err != nil {
			return fmt.Errorf("error reading 'convenio': %w", err)
		}
	}
	return err
}
func (t RecGerada_Vinculo_Devedor) AsPessoaFisicaRecorrencia() (PessoaFisicaRecorrencia, error) {
	var body PessoaFisicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecGerada_Vinculo_Devedor) FromPessoaFisicaRecorrencia(v PessoaFisicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecGerada_Vinculo_Devedor) MergePessoaFisicaRecorrencia(v PessoaFisicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecGerada_Vinculo_Devedor) AsPessoaJuridicaRecorrencia() (PessoaJuridicaRecorrencia, error) {
	var body PessoaJuridicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecGerada_Vinculo_Devedor) FromPessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecGerada_Vinculo_Devedor) MergePessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecGerada_Vinculo_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecGerada_Vinculo_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecNotification_Ativacao_DadosJornada) AsRecNotificationAtivacaoDadosJornada0() (RecNotificationAtivacaoDadosJornada0, error) {
	var body RecNotificationAtivacaoDadosJornada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecNotification_Ativacao_DadosJornada) FromRecNotificationAtivacaoDadosJornada0(v RecNotificationAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecNotification_Ativacao_DadosJornada) MergeRecNotificationAtivacaoDadosJornada0(v RecNotificationAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecNotification_Ativacao_DadosJornada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecNotification_Ativacao_DadosJornada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecNotification_Encerramento) AsRecNotificationEncerramento0() (RecNotificationEncerramento0, error) {
	var body RecNotificationEncerramento0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecNotification_Encerramento) FromRecNotificationEncerramento0(v RecNotificationEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecNotification_Encerramento) MergeRecNotificationEncerramento0(v RecNotificationEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecNotification_Encerramento) AsRecNotificationEncerramento1() (RecNotificationEncerramento1, error) {
	var body RecNotificationEncerramento1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecNotification_Encerramento) FromRecNotificationEncerramento1(v RecNotificationEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecNotification_Encerramento) MergeRecNotificationEncerramento1(v RecNotificationEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecNotification_Encerramento) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecNotification_Encerramento) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t *RecPayload_Recebedor) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["ispbParticipante"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["ispbParticipante"], &old) == nil && reflect.DeepEqual(old, t.IspbParticipante)
		current := reflect.ValueOf(t.IspbParticipante)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.IspbParticipante = next
		}
	}
}
func (t RecPayload_Recebedor) AsPessoaJuridicaRecorrencia() (PessoaJuridicaRecorrencia, error) {
	var body PessoaJuridicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecPayload_Recebedor) FromPessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *RecPayload_Recebedor) MergePessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t RecPayload_Recebedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	object["ispbParticipante"], err = runtime.JSONMarshal(t.IspbParticipante)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'ispbParticipante': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *RecPayload_Recebedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["ispbParticipante"]; found {
		err = runtime.JSONUnmarshal(raw, &t.IspbParticipante)
		if err != nil {
			return fmt.Errorf("error reading 'ispbParticipante': %w", err)
		}
	}
	return err
}
func (t RecPayload_Vinculo_Devedor) AsPessoaFisicaRecorrencia() (PessoaFisicaRecorrencia, error) {
	var body PessoaFisicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecPayload_Vinculo_Devedor) FromPessoaFisicaRecorrencia(v PessoaFisicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecPayload_Vinculo_Devedor) MergePessoaFisicaRecorrencia(v PessoaFisicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecPayload_Vinculo_Devedor) AsPessoaJuridicaRecorrencia() (PessoaJuridicaRecorrencia, error) {
	var body PessoaJuridicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecPayload_Vinculo_Devedor) FromPessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecPayload_Vinculo_Devedor) MergePessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecPayload_Vinculo_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecPayload_Vinculo_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecRevisada_Ativacao_DadosJornada) AsRecRevisadaAtivacaoDadosJornada0() (RecRevisadaAtivacaoDadosJornada0, error) {
	var body RecRevisadaAtivacaoDadosJornada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecRevisada_Ativacao_DadosJornada) FromRecRevisadaAtivacaoDadosJornada0(v RecRevisadaAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecRevisada_Ativacao_DadosJornada) MergeRecRevisadaAtivacaoDadosJornada0(v RecRevisadaAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecRevisada_Ativacao_DadosJornada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecRevisada_Ativacao_DadosJornada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecRevisada_Vinculo_Devedor) AsRecRevisadaVinculoDevedor0() (RecRevisadaVinculoDevedor0, error) {
	var body RecRevisadaVinculoDevedor0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecRevisada_Vinculo_Devedor) FromRecRevisadaVinculoDevedor0(v RecRevisadaVinculoDevedor0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecRevisada_Vinculo_Devedor) MergeRecRevisadaVinculoDevedor0(v RecRevisadaVinculoDevedor0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecRevisada_Vinculo_Devedor) AsRecRevisadaVinculoDevedor1() (RecRevisadaVinculoDevedor1, error) {
	var body RecRevisadaVinculoDevedor1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecRevisada_Vinculo_Devedor) FromRecRevisadaVinculoDevedor1(v RecRevisadaVinculoDevedor1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecRevisada_Vinculo_Devedor) MergeRecRevisadaVinculoDevedor1(v RecRevisadaVinculoDevedor1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecRevisada_Vinculo_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecRevisada_Vinculo_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecSolicitada_Ativacao_DadosJornada) AsRecSolicitadaAtivacaoDadosJornada0() (RecSolicitadaAtivacaoDadosJornada0, error) {
	var body RecSolicitadaAtivacaoDadosJornada0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecSolicitada_Ativacao_DadosJornada) FromRecSolicitadaAtivacaoDadosJornada0(v RecSolicitadaAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecSolicitada_Ativacao_DadosJornada) MergeRecSolicitadaAtivacaoDadosJornada0(v RecSolicitadaAtivacaoDadosJornada0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecSolicitada_Ativacao_DadosJornada) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecSolicitada_Ativacao_DadosJornada) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t RecSolicitada_Vinculo_Devedor) AsPessoaFisicaRecorrencia() (PessoaFisicaRecorrencia, error) {
	var body PessoaFisicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecSolicitada_Vinculo_Devedor) FromPessoaFisicaRecorrencia(v PessoaFisicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecSolicitada_Vinculo_Devedor) MergePessoaFisicaRecorrencia(v PessoaFisicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecSolicitada_Vinculo_Devedor) AsPessoaJuridicaRecorrencia() (PessoaJuridicaRecorrencia, error) {
	var body PessoaJuridicaRecorrencia
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *RecSolicitada_Vinculo_Devedor) FromPessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *RecSolicitada_Vinculo_Devedor) MergePessoaJuridicaRecorrencia(v PessoaJuridicaRecorrencia) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t RecSolicitada_Vinculo_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *RecSolicitada_Vinculo_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t *SolicRecBase_Destinatario) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["conta"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["conta"], &old) == nil && reflect.DeepEqual(old, t.Conta)
		current := reflect.ValueOf(t.Conta)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Conta = next
		}
	}
	if raw, found := object["ispbParticipante"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["ispbParticipante"], &old) == nil && reflect.DeepEqual(old, t.IspbParticipante)
		current := reflect.ValueOf(t.IspbParticipante)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.IspbParticipante = next
		}
	}
}
func (t SolicRecBase_Destinatario) AsCPF() (CPF, error) {
	var body CPF
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *SolicRecBase_Destinatario) FromCPF(v CPF) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *SolicRecBase_Destinatario) MergeCPF(v CPF) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t SolicRecBase_Destinatario) AsCNPJ() (CNPJ, error) {
	var body CNPJ
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *SolicRecBase_Destinatario) FromCNPJ(v CNPJ) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *SolicRecBase_Destinatario) MergeCNPJ(v CNPJ) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t SolicRecBase_Destinatario) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Agencia != nil {
		object["agencia"], err = runtime.JSONMarshal(t.Agencia)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'agencia': %w", err)
		}
	}
	object["conta"], err = runtime.JSONMarshal(t.Conta)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'conta': %w", err)
	}
	object["ispbParticipante"], err = runtime.JSONMarshal(t.IspbParticipante)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'ispbParticipante': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *SolicRecBase_Destinatario) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["agencia"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Agencia)
		if err != nil {
			return fmt.Errorf("error reading 'agencia': %w", err)
		}
	}
	if raw, found := object["conta"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Conta)
		if err != nil {
			return fmt.Errorf("error reading 'conta': %w", err)
		}
	}
	if raw, found := object["ispbParticipante"]; found {
		err = runtime.JSONUnmarshal(raw, &t.IspbParticipante)
		if err != nil {
			return fmt.Errorf("error reading 'ispbParticipante': %w", err)
		}
	}
	return err
}
func (t *SolicRecCompleta_Destinatario) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["conta"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["conta"], &old) == nil && reflect.DeepEqual(old, t.Conta)
		current := reflect.ValueOf(t.Conta)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Conta = next
		}
	}
	if raw, found := object["ispbParticipante"]; found {
		var old, next string
		unchanged := runtime.JSONUnmarshal(held["ispbParticipante"], &old) == nil && reflect.DeepEqual(old, t.IspbParticipante)
		current := reflect.ValueOf(t.IspbParticipante)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.IspbParticipante = next
		}
	}
}
func (t SolicRecCompleta_Destinatario) AsCPF() (CPF, error) {
	var body CPF
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *SolicRecCompleta_Destinatario) FromCPF(v CPF) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *SolicRecCompleta_Destinatario) MergeCPF(v CPF) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t SolicRecCompleta_Destinatario) AsCNPJ() (CNPJ, error) {
	var body CNPJ
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *SolicRecCompleta_Destinatario) FromCNPJ(v CNPJ) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *SolicRecCompleta_Destinatario) MergeCNPJ(v CNPJ) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t SolicRecCompleta_Destinatario) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Agencia != nil {
		object["agencia"], err = runtime.JSONMarshal(t.Agencia)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'agencia': %w", err)
		}
	}
	object["conta"], err = runtime.JSONMarshal(t.Conta)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'conta': %w", err)
	}
	object["ispbParticipante"], err = runtime.JSONMarshal(t.IspbParticipante)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'ispbParticipante': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *SolicRecCompleta_Destinatario) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["agencia"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Agencia)
		if err != nil {
			return fmt.Errorf("error reading 'agencia': %w", err)
		}
	}
	if raw, found := object["conta"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Conta)
		if err != nil {
			return fmt.Errorf("error reading 'conta': %w", err)
		}
	}
	if raw, found := object["ispbParticipante"]; found {
		err = runtime.JSONUnmarshal(raw, &t.IspbParticipante)
		if err != nil {
			return fmt.Errorf("error reading 'ispbParticipante': %w", err)
		}
	}
	return err
}
func (t LoteCobVBody_Cobsv_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *LoteCobVBody_Cobsv_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *LoteCobVBody_Cobsv_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t LoteCobVBody_Cobsv_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *LoteCobVBody_Cobsv_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *LoteCobVBody_Cobsv_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t LoteCobVBody_Cobsv_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Cep != nil {
		object["cep"], err = runtime.JSONMarshal(t.Cep)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cep': %w", err)
		}
	}
	if t.Cidade != nil {
		object["cidade"], err = runtime.JSONMarshal(t.Cidade)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
		}
	}
	if t.Email != nil {
		object["email"], err = runtime.JSONMarshal(t.Email)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'email': %w", err)
		}
	}
	if t.Logradouro != nil {
		object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
		}
	}
	if t.Uf != nil {
		object["uf"], err = runtime.JSONMarshal(t.Uf)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'uf': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *LoteCobVBody_Cobsv_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["email"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Email)
		if err != nil {
			return fmt.Errorf("error reading 'email': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t *LoteCobVBody_Cobsv_Valor_Desconto) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["modalidade"]; found {
		var old, next int32
		unchanged := runtime.JSONUnmarshal(held["modalidade"], &old) == nil && reflect.DeepEqual(old, t.Modalidade)
		current := reflect.ValueOf(t.Modalidade)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Modalidade = next
		}
	}
}
func (t LoteCobVBody_Cobsv_Valor_Desconto) AsLoteCobVBodyCobsvValorDesconto0() (LoteCobVBodyCobsvValorDesconto0, error) {
	var body LoteCobVBodyCobsvValorDesconto0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *LoteCobVBody_Cobsv_Valor_Desconto) FromLoteCobVBodyCobsvValorDesconto0(v LoteCobVBodyCobsvValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *LoteCobVBody_Cobsv_Valor_Desconto) MergeLoteCobVBodyCobsvValorDesconto0(v LoteCobVBodyCobsvValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t LoteCobVBody_Cobsv_Valor_Desconto) AsLoteCobVBodyCobsvValorDesconto1() (LoteCobVBodyCobsvValorDesconto1, error) {
	var body LoteCobVBodyCobsvValorDesconto1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *LoteCobVBody_Cobsv_Valor_Desconto) FromLoteCobVBodyCobsvValorDesconto1(v LoteCobVBodyCobsvValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *LoteCobVBody_Cobsv_Valor_Desconto) MergeLoteCobVBodyCobsvValorDesconto1(v LoteCobVBodyCobsvValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t LoteCobVBody_Cobsv_Valor_Desconto) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	object["modalidade"], err = runtime.JSONMarshal(t.Modalidade)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'modalidade': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *LoteCobVBody_Cobsv_Valor_Desconto) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["modalidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Modalidade)
		if err != nil {
			return fmt.Errorf("error reading 'modalidade': %w", err)
		}
	}
	return err
}
func (t LoteCobVBodyRevisado_Cobsv_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *LoteCobVBodyRevisado_Cobsv_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *LoteCobVBodyRevisado_Cobsv_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t LoteCobVBodyRevisado_Cobsv_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *LoteCobVBodyRevisado_Cobsv_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *LoteCobVBodyRevisado_Cobsv_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t LoteCobVBodyRevisado_Cobsv_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Cep != nil {
		object["cep"], err = runtime.JSONMarshal(t.Cep)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cep': %w", err)
		}
	}
	if t.Cidade != nil {
		object["cidade"], err = runtime.JSONMarshal(t.Cidade)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
		}
	}
	if t.Email != nil {
		object["email"], err = runtime.JSONMarshal(t.Email)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'email': %w", err)
		}
	}
	if t.Logradouro != nil {
		object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
		}
	}
	if t.Uf != nil {
		object["uf"], err = runtime.JSONMarshal(t.Uf)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'uf': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *LoteCobVBodyRevisado_Cobsv_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["email"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Email)
		if err != nil {
			return fmt.Errorf("error reading 'email': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t PostCobrTxidRetentativaData201JSONResponseBody_Encerramento) AsPostCobrTxidRetentativaData201JSONResponseBodyEncerramento0() (PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0, error) {
	var body PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Encerramento) FromPostCobrTxidRetentativaData201JSONResponseBodyEncerramento0(v PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Encerramento) MergePostCobrTxidRetentativaData201JSONResponseBodyEncerramento0(v PostCobrTxidRetentativaData201JSONResponseBodyEncerramento0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PostCobrTxidRetentativaData201JSONResponseBody_Encerramento) AsPostCobrTxidRetentativaData201JSONResponseBodyEncerramento1() (PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1, error) {
	var body PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Encerramento) FromPostCobrTxidRetentativaData201JSONResponseBodyEncerramento1(v PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Encerramento) MergePostCobrTxidRetentativaData201JSONResponseBodyEncerramento1(v PostCobrTxidRetentativaData201JSONResponseBodyEncerramento1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PostCobrTxidRetentativaData201JSONResponseBody_Encerramento) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Encerramento) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) AsPixValorOriginal() (PixValorOriginal, error) {
	var body PixValorOriginal
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) FromPixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) MergePixValorOriginal(v PixValorOriginal) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) AsPixValorJuros() (PixValorJuros, error) {
	var body PixValorJuros
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) FromPixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) MergePixValorJuros(v PixValorJuros) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) AsPixValorMulta() (PixValorMulta, error) {
	var body PixValorMulta
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) FromPixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) MergePixValorMulta(v PixValorMulta) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) AsPixValorAbatimento() (PixValorAbatimento, error) {
	var body PixValorAbatimento
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) FromPixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) MergePixValorAbatimento(v PixValorAbatimento) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) AsPixValorDesconto() (PixValorDesconto, error) {
	var body PixValorDesconto
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) FromPixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) MergePixValorDesconto(v PixValorDesconto) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	return b, err
}
func (t *PostCobrTxidRetentativaData201JSONResponseBody_Pix_ComponentesValor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	return err
}
func (t PatchLotecobvIdJSONBody_Cobsv_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PatchLotecobvIdJSONBody_Cobsv_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PatchLotecobvIdJSONBody_Cobsv_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PatchLotecobvIdJSONBody_Cobsv_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PatchLotecobvIdJSONBody_Cobsv_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PatchLotecobvIdJSONBody_Cobsv_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PatchLotecobvIdJSONBody_Cobsv_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Cep != nil {
		object["cep"], err = runtime.JSONMarshal(t.Cep)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cep': %w", err)
		}
	}
	if t.Cidade != nil {
		object["cidade"], err = runtime.JSONMarshal(t.Cidade)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
		}
	}
	if t.Email != nil {
		object["email"], err = runtime.JSONMarshal(t.Email)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'email': %w", err)
		}
	}
	if t.Logradouro != nil {
		object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
		}
	}
	if t.Uf != nil {
		object["uf"], err = runtime.JSONMarshal(t.Uf)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'uf': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *PatchLotecobvIdJSONBody_Cobsv_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["email"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Email)
		if err != nil {
			return fmt.Errorf("error reading 'email': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t PutLotecobvIdJSONBody_Cobsv_Devedor) AsPessoaFisica() (PessoaFisica, error) {
	var body PessoaFisica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PutLotecobvIdJSONBody_Cobsv_Devedor) FromPessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PutLotecobvIdJSONBody_Cobsv_Devedor) MergePessoaFisica(v PessoaFisica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PutLotecobvIdJSONBody_Cobsv_Devedor) AsPessoaJuridica() (PessoaJuridica, error) {
	var body PessoaJuridica
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PutLotecobvIdJSONBody_Cobsv_Devedor) FromPessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	t.union = b
	return err
}
func (t *PutLotecobvIdJSONBody_Cobsv_Devedor) MergePessoaJuridica(v PessoaJuridica) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	return err
}
func (t PutLotecobvIdJSONBody_Cobsv_Devedor) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	if t.Cep != nil {
		object["cep"], err = runtime.JSONMarshal(t.Cep)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cep': %w", err)
		}
	}
	if t.Cidade != nil {
		object["cidade"], err = runtime.JSONMarshal(t.Cidade)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'cidade': %w", err)
		}
	}
	if t.Email != nil {
		object["email"], err = runtime.JSONMarshal(t.Email)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'email': %w", err)
		}
	}
	if t.Logradouro != nil {
		object["logradouro"], err = runtime.JSONMarshal(t.Logradouro)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'logradouro': %w", err)
		}
	}
	if t.Uf != nil {
		object["uf"], err = runtime.JSONMarshal(t.Uf)
		if err != nil {
			return nil, fmt.Errorf("error marshaling 'uf': %w", err)
		}
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *PutLotecobvIdJSONBody_Cobsv_Devedor) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["cep"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cep)
		if err != nil {
			return fmt.Errorf("error reading 'cep': %w", err)
		}
	}
	if raw, found := object["cidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Cidade)
		if err != nil {
			return fmt.Errorf("error reading 'cidade': %w", err)
		}
	}
	if raw, found := object["email"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Email)
		if err != nil {
			return fmt.Errorf("error reading 'email': %w", err)
		}
	}
	if raw, found := object["logradouro"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Logradouro)
		if err != nil {
			return fmt.Errorf("error reading 'logradouro': %w", err)
		}
	}
	if raw, found := object["uf"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Uf)
		if err != nil {
			return fmt.Errorf("error reading 'uf': %w", err)
		}
	}
	return err
}
func (t *PutLotecobvIdJSONBody_Cobsv_Valor_Desconto) adoptUnion(previous, b json.RawMessage) {
	object := make(map[string]json.RawMessage)
	if runtime.JSONUnmarshal(b, &object) != nil {
		return
	}
	held := make(map[string]json.RawMessage)
	_ = runtime.JSONUnmarshal(previous, &held)
	if raw, found := object["modalidade"]; found {
		var old, next int32
		unchanged := runtime.JSONUnmarshal(held["modalidade"], &old) == nil && reflect.DeepEqual(old, t.Modalidade)
		current := reflect.ValueOf(t.Modalidade)
		if (unchanged || !current.IsValid() || current.IsZero()) && runtime.JSONUnmarshal(raw, &next) == nil {
			t.Modalidade = next
		}
	}
}
func (t PutLotecobvIdJSONBody_Cobsv_Valor_Desconto) AsPutLotecobvIdJSONBodyCobsvValorDesconto0() (PutLotecobvIdJSONBodyCobsvValorDesconto0, error) {
	var body PutLotecobvIdJSONBodyCobsvValorDesconto0
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PutLotecobvIdJSONBody_Cobsv_Valor_Desconto) FromPutLotecobvIdJSONBodyCobsvValorDesconto0(v PutLotecobvIdJSONBodyCobsvValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *PutLotecobvIdJSONBody_Cobsv_Valor_Desconto) MergePutLotecobvIdJSONBodyCobsvValorDesconto0(v PutLotecobvIdJSONBodyCobsvValorDesconto0) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t PutLotecobvIdJSONBody_Cobsv_Valor_Desconto) AsPutLotecobvIdJSONBodyCobsvValorDesconto1() (PutLotecobvIdJSONBodyCobsvValorDesconto1, error) {
	var body PutLotecobvIdJSONBodyCobsvValorDesconto1
	err := runtime.JSONUnmarshal(t.union, &body)
	return body, err
}
func (t *PutLotecobvIdJSONBody_Cobsv_Valor_Desconto) FromPutLotecobvIdJSONBodyCobsvValorDesconto1(v PutLotecobvIdJSONBodyCobsvValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	previous := t.union
	t.union = b
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t *PutLotecobvIdJSONBody_Cobsv_Valor_Desconto) MergePutLotecobvIdJSONBodyCobsvValorDesconto1(v PutLotecobvIdJSONBodyCobsvValorDesconto1) error {
	b, err := runtime.JSONMarshal(v)
	if err != nil {
		return err
	}
	previous := t.union
	merged, err := runtime.JSONMerge(t.union, b)
	t.union = merged
	if err == nil {
		t.adoptUnion(previous, b)
	}
	return err
}
func (t PutLotecobvIdJSONBody_Cobsv_Valor_Desconto) MarshalJSON() ([]byte, error) {
	b, err := t.union.MarshalJSON()
	if err != nil {
		return nil, err
	}
	object := make(map[string]json.RawMessage)
	if t.union != nil {
		err = runtime.JSONUnmarshal(b, &object)
		if err != nil {
			return nil, err
		}
	}
	object["modalidade"], err = runtime.JSONMarshal(t.Modalidade)
	if err != nil {
		return nil, fmt.Errorf("error marshaling 'modalidade': %w", err)
	}
	b, err = runtime.JSONMarshal(object)
	return b, err
}
func (t *PutLotecobvIdJSONBody_Cobsv_Valor_Desconto) UnmarshalJSON(b []byte) error {
	err := t.union.UnmarshalJSON(b)
	if err != nil {
		return err
	}
	object := make(map[string]json.RawMessage)
	err = runtime.JSONUnmarshal(b, &object)
	if err != nil {
		return err
	}
	if raw, found := object["modalidade"]; found {
		err = runtime.JSONUnmarshal(raw, &t.Modalidade)
		if err != nil {
			return fmt.Errorf("error reading 'modalidade': %w", err)
		}
	}
	return err
}

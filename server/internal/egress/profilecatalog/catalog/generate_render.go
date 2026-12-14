package catalog

import (
	"fmt"
	"strings"
)

func renderProfile(p Profile) string {
	var b strings.Builder
	fmt.Fprintf(&b, "var %s = ClientProfile{\n", varName(p.Name))
	b.WriteString("\tclientHelloID: tls.ClientHelloID{\n")
	fmt.Fprintf(&b, "\t\tClient:               %s,\n", goString(p.Client))
	fmt.Fprintf(&b, "\t\tRandomExtensionOrder: %t,\n", p.RandomOrder)
	fmt.Fprintf(&b, "\t\tVersion:              %s,\n", goString(p.Version))
	if len(p.Seed) > 0 {
		fmt.Fprintf(&b, "\t\tSeed:                 &tls.PRNGSeed{%s},\n", emitByteItems(p.Seed))
	} else {
		b.WriteString("\t\tSeed:                 nil,\n")
	}
	b.WriteString("\t\tSpecFactory: func() (tls.ClientHelloSpec, error) {\n")
	b.WriteString("\t\t\treturn tls.ClientHelloSpec{\n")
	fmt.Fprintf(&b, "\t\t\t\tCipherSuites: %s,\n", emitUint16List(p.TLS.CipherSuites))
	fmt.Fprintf(&b, "\t\t\t\tCompressionMethods: %s,\n", emitTypedList("[]byte", "tls", "", p.TLS.CompressionMethods))
	b.WriteString("\t\t\t\tExtensions: []tls.TLSExtension{\n")
	for _, e := range p.TLS.Extensions {
		b.WriteString("\t\t\t\t\t" + renderExtension(e) + ",\n")
	}
	b.WriteString("\t\t\t\t},\n")
	b.WriteString("\t\t\t}, nil\n")
	b.WriteString("\t\t},\n")
	b.WriteString("\t},\n")

	b.WriteString(renderHTTP2(p.HTTP2))
	if p.StreamID != 0 {
		fmt.Fprintf(&b, "\tstreamID: %d,\n", p.StreamID)
	}
	if p.AllowHTTP {
		b.WriteString("\tallowHTTP: true,\n")
	}
	b.WriteString("}\n")
	return b.String()
}

func renderHTTP2(h HTTP2Spec) string {
	var b strings.Builder
	if len(h.Settings) > 0 {
		b.WriteString("\tsettings: map[http2.SettingID]uint32{\n")
		for _, s := range h.Settings {
			fmt.Fprintf(&b, "\t\t%s: %d,\n", emitSettingID(s), s.Value)
		}
		b.WriteString("\t},\n")
		b.WriteString("\tsettingsOrder: []http2.SettingID{\n")
		for _, s := range h.Settings {
			fmt.Fprintf(&b, "\t\t%s,\n", emitSettingID(s))
		}
		b.WriteString("\t},\n")
	}
	if len(h.PseudoHeaderOrder) > 0 {
		b.WriteString("\tpseudoHeaderOrder: []string{\n")
		for _, ph := range h.PseudoHeaderOrder {
			fmt.Fprintf(&b, "\t\t%s,\n", goString(ph))
		}
		b.WriteString("\t},\n")
	}
	if h.ConnectionFlow != 0 {
		fmt.Fprintf(&b, "\tconnectionFlow: %d,\n", h.ConnectionFlow)
	}
	if h.HeaderPriority != nil {
		b.WriteString("\theaderPriority: &http2.PriorityParam{\n")
		b.WriteString(renderPriorityParams(h.HeaderPriority))
		b.WriteString("\t},\n")
	}
	if len(h.Priorities) > 0 {
		b.WriteString("\tpriorities: []Priority{\n")
		for _, pr := range h.Priorities {
			fmt.Fprintf(&b, "\t\t{StreamID: %d, PriorityParam: http2.PriorityParam{\n", pr.StreamID)
			b.WriteString(renderPriorityParams(&pr))
			b.WriteString("\t\t}},\n")
		}
		b.WriteString("\t},\n")
	}
	return b.String()
}

func renderPriorityParams(pr *PrioritySpec) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\t\t\tStreamDep: %d,\n", pr.StreamDep)
	fmt.Fprintf(&b, "\t\t\tExclusive: %t,\n", pr.Exclusive)
	fmt.Fprintf(&b, "\t\t\tWeight:    %d,\n", pr.Weight)
	return b.String()
}

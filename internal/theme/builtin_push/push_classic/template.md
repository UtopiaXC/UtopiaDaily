# {{.DigestTitle}}

{{.SiteName}} | {{.GeneratedDate}}

{{range $idx, $art := .Articles}}- [{{stripMarkdown $art.Title}}]({{$art.ExternalURL}}) - {{$art.SourceName}} {{if $art.PublishedAt}}({{$art.PublishedAt}}){{end}}
{{if and (index $.Config "show_summary") $art.Summary}}  {{truncate (stripMarkdown $art.Summary) 180}}
{{else if and (not $art.SummaryOnly) $art.BodyCollapsed $art.CollapsedPreview}}  {{$art.CollapsedPreview}}
{{end}}{{end}}

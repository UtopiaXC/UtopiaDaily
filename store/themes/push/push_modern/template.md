## {{.DigestTitle}}

{{.SiteName}} · {{.GeneratedDate}}

{{range $idx, $art := .Articles}}### {{stripMarkdown $art.Title}}
- Source: {{$art.SourceName}}{{if $art.PublishedAt}} · {{$art.PublishedAt}}{{end}}
{{if $art.ExternalURL}}- Link: {{$art.ExternalURL}}
{{end}}{{if and (index $.Config "show_summary") $art.Summary}}
{{truncate (stripMarkdown $art.Summary) 200}}
{{end}}
{{end}}

package caldav

import (
	"testing"

	"github.com/samedi/caldav-go/test"
)

func TestPropfindCalendarColor(t *testing.T) {
	stg := test.NewMemoryStorage()
	stg.AddNonCalendarCollection("/users/home/")
	stg.AddColoredCollection("/users/home/colored/", "#FF2968FF")
	stg.AddResource("/users/home/plain/", "")

	requestXML := `
	<?xml version="1.0" encoding="utf-8" ?>
	<D:propfind xmlns:D="DAV:" xmlns:A="http://apple.com/ns/ical/">
		<D:prop>
			<A:calendar-color/>
		</D:prop>
	</D:propfind>
	`

	request := newRequest("PROPFIND", "/users/home/", requestXML)
	request.Header.Set("Depth", "1")
	resp := HandleRequestWithConfig(request, Config{Storage: stg})

	expectedRespBody := `
	<?xml version="1.0" encoding="UTF-8"?>
	<D:multistatus xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav" xmlns:CS="http://calendarserver.org/ns/" xmlns:ICAL="http://apple.com/ns/ical/">
		<D:response>
			<D:href>/users/home</D:href>
			<D:propstat>
				<D:prop>
					<ICAL:calendar-color/>
				</D:prop>
				<D:status>HTTP/1.1 404 Not Found</D:status>
			</D:propstat>
		</D:response>
		<D:response>
			<D:href>/users/home/colored</D:href>
			<D:propstat>
				<D:prop>
					<ICAL:calendar-color>#FF2968FF</ICAL:calendar-color>
				</D:prop>
				<D:status>HTTP/1.1 200 OK</D:status>
			</D:propstat>
		</D:response>
		<D:response>
			<D:href>/users/home/plain</D:href>
			<D:propstat>
				<D:prop>
					<ICAL:calendar-color/>
				</D:prop>
				<D:status>HTTP/1.1 404 Not Found</D:status>
			</D:propstat>
		</D:response>
	</D:multistatus>
	`

	test.AssertInt(resp.Status, 207, t)
	test.AssertMultistatusXML(resp.Body, expectedRespBody, t)
}

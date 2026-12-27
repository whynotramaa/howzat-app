package progress

import (
	"fmt"
	"strconv"

	"github.com/whynotramaa/howzat-app/server/internal/branding"
	"github.com/whynotramaa/howzat-app/server/internal/pdf"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

func (s *Service) reportPDF(c *web.Context) (any, error) {
	r, err := s.load(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	view, err := s.reportView(c, s.Store.Q(), r)
	if err != nil {
		return nil, err
	}
	return s.paper(c.Academy, view)
}

func (s *Service) myReportPDF(c *web.Context) (any, error) {
	view, v, err := s.published(c)
	if err != nil {
		return nil, err
	}
	a, err := s.Store.Q().GetAcademy(c, v.AcademyID)
	if err != nil {
		return nil, err
	}
	return s.paper(a, view)
}

func (s *Service) paper(a db.Academy, r Report) (web.File, error) {
	brand, err := branding.Of(s.Config.DataDir, a)
	if err != nil {
		return web.File{}, err
	}
	in := r.Content
	d := pdf.New(brand, in.Player)
	d.Quiet("Report card, " + pdf.Between(in.FromDay, in.ToDay))
	if r.PublishedAt == "" {
		d.Quiet("Draft. Not published yet.")
	}
	if in.Comment != "" {
		d.Heading("Coach's comment")
		d.Text(in.Comment)
		d.Quiet(in.Coach)
	}
	if len(in.Ratings) > 0 {
		d.Heading("Skills")
		rows := [][]string{}
		for _, v := range in.Ratings {
			rows = append(rows, []string{v.Label, strconv.Itoa(v.Score) + " of 5"})
		}
		d.Table([]string{"Skill", "Rating"}, []float64{0.7, 0.3}, rows)
	}
	d.Heading("Attendance and matches")
	d.Text(attendanceText(in.Attendance, in.Previous))
	d.Text(fmt.Sprintf("Matches played: %d", in.Matches))
	if len(in.Stats) > 0 {
		d.Heading("Stats")
		rows := [][]string{}
		for _, v := range in.Stats {
			before := v.Before
			if before == "" {
				before = "No matches"
			}
			rows = append(rows, []string{v.Label, v.Text, before})
		}
		d.Table([]string{"Stat", "This period", "Period before"}, []float64{0.5, 0.25, 0.25}, rows)
	}
	if len(in.Tags) > 0 {
		d.Heading("From coaches' notes")
		for _, t := range in.Tags {
			d.Text(t.Label + ": " + t.Text)
		}
	}
	if len(in.Goals) > 0 {
		d.Heading("Goals")
		rows := [][]string{}
		for _, g := range in.Goals {
			state := "In progress"
			switch {
			case g.DoneAt != "":
				state = "Done"
			case g.Percent != nil:
				state = strconv.Itoa(*g.Percent) + "%"
			}
			rows = append(rows, []string{g.Title, state})
		}
		d.Table([]string{"Goal", "Progress"}, []float64{0.75, 0.25}, rows)
	}
	return d.File("report-" + in.ToDay + ".pdf")
}

func attendanceText(now, before Turnout) string {
	if now.Percent == nil {
		return "No attendance was taken."
	}
	text := fmt.Sprintf("Attended %d of %d sessions (%d%%)", now.Attended, now.Total, *now.Percent)
	if before.Percent != nil {
		text += fmt.Sprintf(", %d%% in the period before", *before.Percent)
	}
	return text + "."
}

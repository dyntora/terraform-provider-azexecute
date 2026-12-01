package provider

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf16"

	azclient "github.com/dyntora/terraform-provider-azexecute/internal/client"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type timeSlotResource struct{ client *azclient.Client }
type timeSlotModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Start           types.String `tfsdk:"start"`
	End             types.String `tfsdk:"end"`
	Behavior        types.String `tfsdk:"behavior"`
	Audience        types.String `tfsdk:"audience"`
	TeamID          types.Int64  `tfsdk:"team_id"`
	OperatorManaged types.Bool   `tfsdk:"operator_managed"`
}

func NewTimeSlotResource() resource.Resource { return &timeSlotResource{} }
func (r *timeSlotResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_time_slot"
}
func (r *timeSlotResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = clientFromProviderData(req.ProviderData, &resp.Diagnostics)
}
func (r *timeSlotResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "A reusable freeze period or allowed window.", Attributes: map[string]schema.Attribute{
		"id":               schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"behavior":         schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("freeze")},
		"name":             schema.StringAttribute{Required: true},
		"start":            schema.StringAttribute{Required: true, Description: "Inclusive RFC 3339 start, with a time zone."},
		"end":              schema.StringAttribute{Required: true, Description: "Exclusive RFC 3339 end, with a time zone."},
		"audience":         schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("personal"), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"team_id":          schema.Int64Attribute{Optional: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
		"operator_managed": schema.BoolAttribute{Computed: true, Description: "The definition was created by an Operator or TenantAdmin."},
	}}
}

func slotUUID(s string) bool {
	id, err := uuid.Parse(s)
	return err == nil && id != uuid.Nil && strings.EqualFold(s, id.String())
}
func parseSlotTime(value string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil || t.UTC().Year() < 1 || t.UTC().Year() > 9999 || t.Year() < 1 || t.Year() > 9999 || t.Nanosecond()%1000 != 0 {
		return time.Time{}, fmt.Errorf("Use an RFC 3339 timestamp with a time zone and up to six fractional digits.")
	}
	return t.UTC(), nil
}
func slotConfiguration(m timeSlotModel) (azclient.TimeSlotConfiguration, diag.Diagnostics) {
	var d diag.Diagnostics
	cfg := azclient.TimeSlotConfiguration{Name: m.Name.ValueString(), Audience: m.Audience.ValueString()}
	cfg.Behavior = m.Behavior.ValueString()
	if m.Behavior.IsNull() {
		cfg.Behavior = "freeze"
	}
	if !m.Behavior.IsUnknown() && cfg.Behavior != "freeze" && cfg.Behavior != "allowed" {
		d.AddAttributeError(path.Root("behavior"), "Invalid TimeSlot behavior", "Choose freeze or allowed.")
	}
	if !m.Name.IsUnknown() && (cfg.Name == "" || strings.TrimSpace(cfg.Name) != cfg.Name || len(utf16.Encode([]rune(cfg.Name))) > 120) {
		d.AddAttributeError(path.Root("name"), "Invalid TimeSlot name", "Use 1–120 characters without leading or trailing whitespace.")
	}
	if !m.Start.IsUnknown() {
		var err error
		cfg.Start, err = parseSlotTime(m.Start.ValueString())
		if err != nil {
			d.AddAttributeError(path.Root("start"), "Invalid start", err.Error())
		}
	}
	if !m.End.IsUnknown() {
		var err error
		cfg.End, err = parseSlotTime(m.End.ValueString())
		if err != nil {
			d.AddAttributeError(path.Root("end"), "Invalid end", err.Error())
		}
	}
	if !m.Start.IsUnknown() && !m.End.IsUnknown() && !d.HasError() && !cfg.End.After(cfg.Start) {
		d.AddAttributeError(path.Root("end"), "Invalid time range", "end must be later than start.")
	}
	if !m.TeamID.IsUnknown() && !m.TeamID.IsNull() {
		id := m.TeamID.ValueInt64()
		cfg.TeamID = &id
		if id <= 0 || id > 2147483647 {
			d.AddError("Invalid team ID", "Use a positive AZExecute group ID.")
		}
	}
	if !m.Audience.IsUnknown() {
		if m.Audience.IsNull() {
			cfg.Audience = "personal"
		}
		switch cfg.Audience {
		case "personal", "team", "tenant":
		default:
			d.AddError("Invalid audience", "Choose personal, team or tenant.")
		}
		if !m.TeamID.IsUnknown() && (cfg.Audience == "team") != (cfg.TeamID != nil) {
			d.AddError("Invalid team selection", "Set team_id only for the team audience. The team audience requires team_id.")
		}
	}
	return cfg, d
}
func slotTimeState(previous types.String, t time.Time) types.String {
	if current, err := parseSlotTime(previous.ValueString()); err == nil && current.Equal(t) {
		return previous
	}
	return types.StringValue(t.UTC().Format(time.RFC3339Nano))
}
func (m *timeSlotModel) set(s *azclient.TimeSlot) {
	cfg := s.Configuration
	if !strings.EqualFold(m.ID.ValueString(), s.ID) {
		m.ID = types.StringValue(s.ID)
	}
	m.Name = types.StringValue(cfg.Name)
	m.Start = slotTimeState(m.Start, cfg.Start)
	m.End = slotTimeState(m.End, cfg.End)
	m.Behavior = types.StringValue(cfg.Behavior)
	m.Audience = types.StringValue(cfg.Audience)
	m.TeamID = types.Int64PointerValue(cfg.TeamID)
	m.OperatorManaged = types.BoolPointerValue(s.OperatorManaged)
}
func (r *timeSlotResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m timeSlotModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if !resp.Diagnostics.HasError() {
		_, d := slotConfiguration(m)
		resp.Diagnostics.Append(d...)
	}
}
func (r *timeSlotResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m timeSlotModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	cfg, d := slotConfiguration(m)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := uuid.NewString()
	s, err := r.client.CreateTimeSlot(ctx, id, cfg)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create TimeSlot", fmt.Sprintf("%s. Recovery ID: %s", err, id))
		return
	}
	m.set(s)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *timeSlotResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m timeSlotModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	s, err := r.client.GetTimeSlot(ctx, m.ID.ValueString())
	if azclient.IsTimeSlotNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read TimeSlot", err.Error())
		return
	}
	m.set(s)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *timeSlotResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m, old timeSlotModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	if resp.Diagnostics.HasError() {
		return
	}
	desired, d := slotConfiguration(m)
	resp.Diagnostics.Append(d...)
	expected, d := slotConfiguration(old)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	s, err := r.client.UpdateTimeSlot(ctx, old.ID.ValueString(), desired, expected)
	if err != nil {
		resp.Diagnostics.AddError("Unable to update TimeSlot", err.Error())
		return
	}
	m.set(s)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *timeSlotResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m timeSlotModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	cfg, d := slotConfiguration(m)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteTimeSlot(ctx, m.ID.ValueString(), cfg); err != nil && !azclient.IsTimeSlotNotFound(err) {
		resp.Diagnostics.AddError("Unable to delete TimeSlot", err.Error())
	}
}
func (r *timeSlotResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !slotUUID(req.ID) {
		resp.Diagnostics.AddError("Invalid TimeSlot ID", "Use the TimeSlot UUID.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

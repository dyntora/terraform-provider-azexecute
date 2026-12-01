package provider

import (
	"context"
	azclient "github.com/dyntora/terraform-provider-azexecute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

type timeSlotDataSource struct{ client *azclient.Client }

func NewTimeSlotDataSource() datasource.DataSource { return &timeSlotDataSource{} }
func (d *timeSlotDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_time_slot"
}
func (d *timeSlotDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFromProviderData(req.ProviderData, &resp.Diagnostics)
}
func (d *timeSlotDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Looks up a reusable TimeSlot by UUID or unique exact name.", Attributes: map[string]schema.Attribute{
		"id": schema.StringAttribute{Optional: true, Computed: true}, "name": schema.StringAttribute{Optional: true, Computed: true}, "start": schema.StringAttribute{Computed: true}, "end": schema.StringAttribute{Computed: true},
		"behavior": schema.StringAttribute{Computed: true}, "audience": schema.StringAttribute{Computed: true}, "team_id": schema.Int64Attribute{Computed: true}, "operator_managed": schema.BoolAttribute{Computed: true},
	}}
}
func (d *timeSlotDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m timeSlotModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if m.ID.IsNull() == m.Name.IsNull() {
		resp.Diagnostics.AddError("Invalid TimeSlot lookup", "Set exactly one of id or name.")
		return
	}
	var s *azclient.TimeSlot
	var err error
	if !m.ID.IsNull() {
		if !slotUUID(m.ID.ValueString()) {
			resp.Diagnostics.AddError("Invalid TimeSlot ID", "Use a TimeSlot UUID.")
			return
		}
		s, err = d.client.GetTimeSlot(ctx, m.ID.ValueString())
	} else {
		s, err = d.client.LookupTimeSlot(ctx, m.Name.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to look up TimeSlot", err.Error())
		return
	}
	m.set(s)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

package provider

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	azclient "github.com/dyntora/terraform-provider-azexecute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type timeSlotAssignmentResource struct{ client *azclient.Client }
type timeSlotAssignmentModel struct {
	Behavior        types.String `tfsdk:"behavior"`
	ID              types.String `tfsdk:"id"`
	SlotID          types.String `tfsdk:"time_slot_id"`
	Kind            types.String `tfsdk:"target_type"`
	Target          types.String `tfsdk:"target_id"`
	OperatorManaged types.Bool   `tfsdk:"operator_managed"`
}

func NewTimeSlotAssignmentResource() resource.Resource { return &timeSlotAssignmentResource{} }
func (r *timeSlotAssignmentResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_time_slot_assignment"
}
func (r *timeSlotAssignmentResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = clientFromProviderData(req.ProviderData, &resp.Diagnostics)
}
func (r *timeSlotAssignmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	key := schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	resp.Schema = schema.Schema{Description: "Applies a TimeSlot to one application, automation task or certificate template.", Attributes: map[string]schema.Attribute{
		"behavior": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("default")},
		"id":       schema.StringAttribute{Computed: true}, "time_slot_id": key, "target_type": key, "target_id": key, "operator_managed": schema.BoolAttribute{Computed: true},
	}}
}
func (m timeSlotAssignmentModel) validate() diag.Diagnostics {
	var d diag.Diagnostics
	if !m.Behavior.IsUnknown() && !m.Behavior.IsNull() {
		switch m.Behavior.ValueString() {
		case "default", "allowed", "freeze":
		default:
			d.AddError("Invalid behavior", "Choose default, freeze or allowed.")
		}
	}
	if !m.SlotID.IsUnknown() && !slotUUID(m.SlotID.ValueString()) {
		d.AddError("Invalid TimeSlot ID", "Use a TimeSlot UUID.")
	}
	if !m.Kind.IsUnknown() {
		switch m.Kind.ValueString() {
		case "application", "certificate_template":
			if !m.Target.IsUnknown() && !slotUUID(m.Target.ValueString()) {
				d.AddError("Invalid target", "Use an AZExecute application entity UUID or certificate template UUID.")
			}
		case "automation_task":
			if !m.Target.IsUnknown() {
				id, err := strconv.ParseInt(m.Target.ValueString(), 10, 32)
				if err != nil || id <= 0 || strconv.FormatInt(id, 10) != m.Target.ValueString() {
					d.AddError("Invalid task ID", "Use a positive decimal automation task ID without leading zeros.")
				}
			}
		default:
			d.AddError("Invalid target type", "Choose application, automation_task or certificate_template.")
		}
	}
	return d
}
func (m timeSlotAssignmentModel) apiKind() string {
	switch m.Kind.ValueString() {
	case "automation_task":
		return "task"
	case "certificate_template":
		return "certificate"
	default:
		return "application"
	}
}
func (m *timeSlotAssignmentModel) apply(a *azclient.TimeSlotAssignment) {
	m.ID = types.StringValue(strings.ToLower(a.SlotID) + "/" + m.Kind.ValueString() + "/" + strings.ToLower(a.TargetID))
	m.Behavior = types.StringValue(a.Behavior)
	m.OperatorManaged = types.BoolPointerValue(a.OperatorManaged)
}
func (r *timeSlotAssignmentResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m timeSlotAssignmentModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(m.validate()...)
	}
}
func (r *timeSlotAssignmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m timeSlotAssignmentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(m.validate()...)
	if resp.Diagnostics.HasError() {
		return
	}
	a, err := r.client.TimeSlotBinding(ctx, http.MethodPut, m.SlotID.ValueString(), m.apiKind(), m.Target.ValueString(), m.Behavior.ValueString(), "absent")
	if err != nil {
		resp.Diagnostics.AddError("Unable to apply TimeSlot", err.Error())
		return
	}
	m.apply(a)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *timeSlotAssignmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m timeSlotAssignmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	a, err := r.client.TimeSlotBinding(ctx, http.MethodGet, m.SlotID.ValueString(), m.apiKind(), m.Target.ValueString(), "", "")
	if azclient.IsTimeSlotNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read TimeSlot assignment", err.Error())
		return
	}
	m.apply(a)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *timeSlotAssignmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m, old timeSlotAssignmentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	if resp.Diagnostics.HasError() {
		return
	}
	a, err := r.client.TimeSlotBinding(ctx, http.MethodPut, m.SlotID.ValueString(), m.apiKind(), m.Target.ValueString(), m.Behavior.ValueString(), old.Behavior.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to update TimeSlot behavior", err.Error())
		return
	}
	m.apply(a)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *timeSlotAssignmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m timeSlotAssignmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, err := r.client.TimeSlotBinding(ctx, http.MethodDelete, m.SlotID.ValueString(), m.apiKind(), m.Target.ValueString(), "", "")
	if err != nil && !azclient.IsTimeSlotNotFound(err) {
		resp.Diagnostics.AddError("Unable to detach TimeSlot", err.Error())
	}
}
func (r *timeSlotAssignmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 3 {
		resp.Diagnostics.AddError("Invalid assignment ID", "Use time_slot_id/target_type/target_id.")
		return
	}
	m := timeSlotAssignmentModel{ID: types.StringValue(req.ID), SlotID: types.StringValue(parts[0]), Kind: types.StringValue(parts[1]), Target: types.StringValue(parts[2])}
	resp.Diagnostics.Append(m.validate()...)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	}
}

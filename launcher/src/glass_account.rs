//! Settings' Account card in the glass look, as the mockup's: who plays now (a big head, the
//! name, how), saved accounts, and separate sign-in cards for Microsoft and Ely.by.

use super::*;
use crate::glass_ui::{self as ui, white, Tone};
use horizon_theme::glass::{ink, radius};

impl Launcher {
    pub(super) fn glass_account(&mut self, cx: &mut Context<Self>) -> Div {
        let wide = self.window_width >= crate::glass_home::WIDE;
        let right = self.glass_sign_in_cards(cx);
        if self.accounts.selected().is_none() {
            return right.w_full();
        }
        let left = self.glass_who_plays();
        if wide {
            div()
                .flex()
                .flex_row()
                .gap(px(8.))
                .child(left.flex_1().min_w(px(280.)).p(px(20.)))
                .child(right.flex_none().w(px(360.)))
        } else {
            div()
                .flex()
                .flex_col()
                .gap(px(16.))
                .child(left.w_full().min_w_0().p(px(20.)))
                .child(right.w_full())
        }
    }

    /// The player now.
    fn glass_who_plays(&self) -> Div {
        let t = self.theme;
        let (uuid, name, status) = match self.accounts.selected() {
            Some(a) => (
                Some(a.uuid.clone()),
                a.name.clone(),
                (
                    Tone::Live,
                    tr(if a.is_ely() {
                        "Ely.by account"
                    } else {
                        "Microsoft account · online servers too"
                    }),
                ),
            ),
            None => (
                None,
                tr("Sign in with Microsoft").to_string(),
                (Tone::Off, tr(account::NEEDS_OWNER)),
            ),
        };
        let head = div()
            .flex_none()
            .size(px(56.))
            .rounded(px(14.))
            .overflow_hidden()
            .child(
                self.profile_heads
                    .draw(uuid.as_deref(), 56., self.scale, &t),
            );
        let header = div().flex().items_center().gap(px(16.)).child(head).child(
            div()
                .flex()
                .flex_col()
                .min_w_0()
                .gap(px(10.))
                .child(
                    div()
                        .font_family(horizon_theme::glass::DISPLAY_FONT)
                        .font_weight(FontWeight::SEMIBOLD)
                        // A compact summary: the top bar and the account rows name the
                        // player too, so this is no page headline.
                        .text_size(px(22.))
                        .line_height(px(28.))
                        .text_color(white(ink::FULL))
                        .truncate()
                        .child(name),
                )
                .child(
                    div()
                        .flex()
                        .items_start()
                        .gap(px(8.))
                        .child(ui::dot(status.0).mt(px(7.)))
                        .child(
                            ui::text(14., FontWeight::NORMAL, 0.65)
                                .flex_1()
                                .min_w_0()
                                .line_height(px(21.))
                                .child(status.1),
                        ),
                ),
        );

        div().flex().flex_col().child(header)
    }

    fn glass_sign_in_cards(&mut self, cx: &mut Context<Self>) -> Div {
        let mut cards = div().flex().flex_col().gap(px(12.));
        if !self.accounts.accounts.is_empty() {
            let (rows, _) = ui::flat_rows(|| self.microsoft_rows(cx));
            cards = cards.child(sign_in_card().p(px(8.)).child(rows));
        }
        cards.child(self.glass_microsoft_card(cx)).child(
            sign_in_card()
                .p(px(24.))
                .gap(px(12.))
                .child(
                    div()
                        .flex()
                        .items_center()
                        .gap(px(12.))
                        .child(crate::ely_page::logo())
                        .child(
                            ui::text(22., FontWeight::SEMIBOLD, ink::FULL)
                                .child(tr("Ely.by account")),
                        ),
                )
                .child(self.ely_form(cx)),
        )
    }

    fn glass_microsoft_card(&self, cx: &mut Context<Self>) -> Div {
        let t = self.theme;
        let (title, detail, action) = self.sign_in_parts(cx);
        let configured = account::client_id().is_some();
        let idle = self.sign_in_state.is_none()
            || matches!(self.sign_in_state, Some(SignInState::Done(_)));
        // Adding an account is the mockup's white button; signing one in again, the code and
        // the waiting keep their own buttons.
        let button: Option<AnyElement> = if configured && idle && self.sign_in_target.is_none() {
            Some(
                keyboard(
                    div()
                        .id("glass-sign-in")
                        .flex()
                        .items_center()
                        .justify_center()
                        .gap(px(10.))
                        .h(px(48.))
                        .w_full()
                        .mt(px(24.))
                        .rounded(px(radius::ROW))
                        .bg(gpui::white())
                        // On a light plate, Microsoft's white button keeps an edge.
                        .when(ui::light(), |d| d.border_1().border_color(ui::white(0.15)))
                        .cursor_pointer()
                        .hover(|s| s.opacity(0.9))
                        .font_family(horizon_theme::glass::FONT)
                        .text_size(px(15.))
                        .font_weight(FontWeight::SEMIBOLD)
                        .text_color(gpui::rgb(0x100a1f))
                        .child(microsoft::logo(18.))
                        .child(tr("Sign in with Microsoft")),
                    &t,
                )
                .on_click(cx.listener(|this, _: &ClickEvent, _, cx| {
                    this.start_sign_in();
                    cx.notify();
                }))
                .into_any_element(),
            )
        } else {
            action.map(|a| div().mt(px(20.)).child(a).into_any_element())
        };
        sign_in_card()
            .p(px(24.))
            .child(
                div()
                    .flex()
                    .items_center()
                    .gap(px(12.))
                    .child(microsoft::logo(24.))
                    .child(ui::text(22., FontWeight::SEMIBOLD, ink::FULL).child(title)),
            )
            .child(
                ui::text(14., FontWeight::NORMAL, 0.65)
                    .mt(px(8.))
                    .line_height(px(21.7))
                    .child(detail),
            )
            .children(button)
            .when(configured, |d| {
                d.child(
                    ui::text(12., FontWeight::NORMAL, 0.45)
                        .mt(px(12.))
                        .line_height(px(18.))
                        .child(tr(
                            "Microsoft's own page opens in your browser. Horizon never sees your \
                             password.",
                        )),
                )
            })
    }
}

fn sign_in_card() -> Div {
    div()
        .flex()
        .flex_col()
        .rounded(px(16.))
        .bg(white(0.045))
        .border_1()
        .border_color(white(ui::edge::REST))
}
